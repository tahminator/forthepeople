package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

var start = time.Date(2026, time.December, 30, 12, 0, 0, 0, time.UTC)

type fakeConnections struct {
	rows map[uuid.UUID]domain.Connection
}

func (f *fakeConnections) Find(_ context.Context, userID uuid.UUID) (domain.Connection, error) {
	row, ok := f.rows[userID]
	if !ok {
		return domain.Connection{}, errs.ErrNotFound
	}

	return row, nil
}

func (f *fakeConnections) Upsert(_ context.Context, connection domain.Connection) (domain.Connection, error) {
	f.rows[connection.UserID] = connection

	return connection, nil
}

func (f *fakeConnections) ReplaceRefreshToken(_ context.Context, userID uuid.UUID, previous, next string) error {
	if row := f.rows[userID]; row.RefreshTokenCiphertext == previous {
		row.RefreshTokenCiphertext = next
		f.rows[userID] = row
	}

	return nil
}

func (f *fakeConnections) Delete(_ context.Context, userID uuid.UUID) error {
	delete(f.rows, userID)

	return nil
}

func (f *fakeConnections) DeleteRefreshToken(_ context.Context, userID uuid.UUID, ciphertext string) error {
	if f.rows[userID].RefreshTokenCiphertext == ciphertext {
		delete(f.rows, userID)
	}

	return nil
}

type fakeOAuth struct {
	now       func() time.Time
	refreshed []secret.String
	next      string
	err       error
}

func (*fakeOAuth) AuthorizeURL(state string, _ ...oauth2.AuthCodeOption) string {
	return "https://accounts.example.com/authorize?state=" + state
}

func (f *fakeOAuth) Exchange(context.Context, string, ...oauth2.AuthCodeOption) (spotify.Tokens, error) {
	return spotify.Tokens{Access: secret.New("access-0"), Refresh: secret.New("refresh-0"), ExpiresAt: f.now().Add(time.Hour)}, nil
}

func (f *fakeOAuth) Refresh(_ context.Context, refresh secret.String) (spotify.Tokens, error) {
	f.refreshed = append(f.refreshed, refresh)

	return spotify.Tokens{Access: secret.New("access-1"), Refresh: secret.New(f.next), ExpiresAt: f.now().Add(time.Hour)}, f.err
}

type fakeAPI struct {
	state *spotify.PlayerState
	err   error
}

func (f *fakeAPI) Profile(context.Context, secret.String) (spotify.Profile, error) {
	return spotify.Profile{ID: "ada", DisplayName: "Ada"}, f.err
}

func (f *fakeAPI) PlayerState(context.Context, secret.String) (*spotify.PlayerState, error) {
	return f.state, f.err
}

type fakeRecorder struct {
	seen []string
	err  error
}

func (f *fakeRecorder) SignedInOnWeb(_ context.Context, _ uuid.UUID, profile spotify.Profile) error {
	f.seen = append(f.seen, profile.ID)

	return f.err
}

type fixture struct {
	*SpotifyService

	connections *fakeConnections
	oauth       *fakeOAuth
	api         *fakeAPI
	people      *fakeRecorder
	now         time.Time
	userID      uuid.UUID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	sealer, err := encryption.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		connections: &fakeConnections{rows: map[uuid.UUID]domain.Connection{}},
		api:         &fakeAPI{},
		people:      &fakeRecorder{},
		now:         start,
		userID:      uuid.New(),
	}
	clock := func() time.Time { return f.now }
	f.oauth = &fakeOAuth{now: clock, next: "refresh-0"}
	f.SpotifyService = NewSpotifyService(f.connections, sealer, f.oauth, f.api, f.people, clock)

	return f
}

func (f *fixture) connect(t *testing.T) {
	t.Helper()

	begun := f.StartConnect()

	if err := f.FinishConnect(t.Context(), f.userID, ConnectCallback{Code: "code", State: begun.State, Pending: begun.State}); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) wantToken(t *testing.T, want string) {
	t.Helper()

	token, err := f.AccessToken(t.Context(), f.userID)
	if err != nil {
		t.Fatal(err)
	}

	if token.Value != secret.New(want) {
		t.Fatalf("access token is not %q", want)
	}
}

func TestConnectSealsTheRefreshToken(t *testing.T) {
	f := newFixture(t)
	f.connect(t)

	saved := f.connections.rows[f.userID]
	if saved.DisplayName != "Ada" || saved.RefreshTokenCiphertext == "" || strings.Contains(saved.RefreshTokenCiphertext, "refresh-0") {
		t.Fatalf("saved %+v, want Ada with a sealed token", saved)
	}

	f.wantToken(t, "access-0")

	if len(f.oauth.refreshed) != 0 {
		t.Fatal("refreshed a token that was still fresh")
	}
}

func TestFinishConnectChecksState(t *testing.T) {
	for _, pending := range []string{"", "other"} {
		f := newFixture(t)

		err := f.FinishConnect(t.Context(), f.userID, ConnectCallback{Code: "code", State: pending + "x", Pending: pending})
		if !errors.Is(err, ErrStateMismatch) {
			t.Fatalf("FinishConnect() = %v, want ErrStateMismatch", err)
		}
	}
}

func TestAccessTokenRefreshesBeforeExpiry(t *testing.T) {
	f := newFixture(t)
	f.connect(t)
	f.oauth.next = "refresh-1"
	f.now = start.Add(56 * time.Minute)

	f.wantToken(t, "access-1")
	f.wantToken(t, "access-1")

	f.now = start.Add(3 * time.Hour)
	f.wantToken(t, "access-1")

	if len(f.oauth.refreshed) != 2 || f.oauth.refreshed[0] != secret.New("refresh-0") || f.oauth.refreshed[1] != secret.New("refresh-1") {
		t.Fatalf("refreshed %d times, want twice with the rotated token second", len(f.oauth.refreshed))
	}
}

func TestAccessTokenForgetsRevokedConnections(t *testing.T) {
	f := newFixture(t)
	f.connect(t)
	f.now = start.Add(2 * time.Hour)
	f.oauth.err = spotify.ErrRevoked

	if _, err := f.AccessToken(t.Context(), f.userID); !errors.Is(err, domain.ErrNotConnected) {
		t.Fatalf("AccessToken() = %v, want ErrNotConnected", err)
	}

	if len(f.connections.rows) != 0 {
		t.Fatal("the revoked connection was kept")
	}
}

func TestAccessTokenKeepsTheConnectionWhenSpotifyIsDown(t *testing.T) {
	f := newFixture(t)
	f.connect(t)
	f.now = start.Add(2 * time.Hour)
	f.oauth.err = errs.ErrUnavailable

	if _, err := f.AccessToken(t.Context(), f.userID); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("AccessToken() = %v, want ErrUnavailable", err)
	}

	if len(f.connections.rows) != 1 {
		t.Fatal("the connection was forgotten")
	}
}

func TestDisconnectDropsTheCachedToken(t *testing.T) {
	f := newFixture(t)
	f.connect(t)

	if err := f.Disconnect(t.Context(), f.userID); err != nil {
		t.Fatal(err)
	}

	if _, err := f.AccessToken(t.Context(), f.userID); !errors.Is(err, domain.ErrNotConnected) {
		t.Fatalf("AccessToken() = %v, want ErrNotConnected", err)
	}
}

func TestPlayback(t *testing.T) {
	f := newFixture(t)
	f.connect(t)

	playback, err := f.Playback(t.Context(), f.userID)
	if err != nil || playback != nil {
		t.Fatalf("Playback() = %v, %v, want nothing", playback, err)
	}

	f.api.state = &spotify.PlayerState{
		Playing:    true,
		ProgressMs: 1500,
		Item:       &spotify.Track{Name: "Song", Artists: []spotify.Artist{{Name: "One"}, {Name: "Two"}}, DurationMs: 3000},
		Device:     spotify.Device{Name: "Kitchen"},
	}

	playback, err = f.Playback(t.Context(), f.userID)
	if err != nil {
		t.Fatal(err)
	}

	if playback.Track != "Song" || strings.Join(playback.Artists, ",") != "One,Two" || playback.Progress != 1500*time.Millisecond || playback.Device != "Kitchen" {
		t.Fatalf("Playback() = %+v", playback)
	}
}

func TestConnectCountsThePerson(t *testing.T) {
	f := newFixture(t)
	f.people.err = errs.ErrUnavailable
	f.connect(t)

	if len(f.people.seen) != 1 || f.people.seen[0] != "ada" {
		t.Fatalf("counted %v, want ada", f.people.seen)
	}

	f.wantToken(t, "access-0")
}
