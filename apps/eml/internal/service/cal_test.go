package service

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/cal"
	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	calTestURL      = "https://cal.example.com"
	calTestRedirect = "https://eml.example.com/cal/connect/callback"
	calTestOrigin   = "https://eml.example.com"
)

type boundSealer struct{}

func (boundSealer) EncryptBound(plaintext, context string) string {
	return context + "|" + plaintext
}

func (boundSealer) DecryptBound(encoded, context string) (string, error) {
	plaintext, ok := strings.CutPrefix(encoded, context+"|")
	if !ok {
		return "", errors.New("ciphertext bound to another context")
	}

	return plaintext, nil
}

type calStore struct {
	rows    map[uuid.UUID]domain.CalConnection
	deleted []uuid.UUID
}

func (s *calStore) Find(_ context.Context, userID uuid.UUID) (domain.CalConnection, error) {
	row, ok := s.rows[userID]
	if !ok {
		return domain.CalConnection{}, errs.ErrNotFound
	}

	return row, nil
}

func (s *calStore) Save(_ context.Context, userID uuid.UUID, connection domain.NewCalConnection) (domain.CalConnection, error) {
	row := domain.CalConnection{
		UserID:                 userID,
		ClientID:               connection.ClientID,
		RefreshTokenCiphertext: connection.Tokens.RefreshTokenCiphertext,
		AccessTokenCiphertext:  connection.Tokens.AccessTokenCiphertext,
		AccessTokenExpiresAt:   connection.Tokens.AccessTokenExpiresAt,
		Scope:                  connection.Tokens.Scope,
		CreatedAt:              fixedNow,
		UpdatedAt:              fixedNow,
	}
	s.rows[userID] = row

	return row, nil
}

func (s *calStore) UpdateTokens(_ context.Context, userID uuid.UUID, tokens domain.CalTokens) error {
	row, ok := s.rows[userID]
	if !ok {
		return errs.ErrNotFound
	}

	row.RefreshTokenCiphertext = tokens.RefreshTokenCiphertext
	row.AccessTokenCiphertext = tokens.AccessTokenCiphertext
	row.AccessTokenExpiresAt = tokens.AccessTokenExpiresAt
	row.Scope = tokens.Scope
	s.rows[userID] = row

	return nil
}

func (s *calStore) Delete(_ context.Context, userID uuid.UUID) error {
	if _, ok := s.rows[userID]; !ok {
		return errs.ErrNotFound
	}

	delete(s.rows, userID)
	s.deleted = append(s.deleted, userID)

	return nil
}

type calMailboxes struct {
	repository.MailboxRepository
	rows []domain.Mailbox
}

func (m calMailboxes) Find(_ context.Context, userID, id uuid.UUID) (domain.Mailbox, error) {
	for _, row := range m.rows {
		if row.UserID == userID && row.ID == id {
			return row, nil
		}
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

type calFake struct {
	exchange    cal.Tokens
	exchangeErr error
	refresh     []cal.Tokens
	refreshErr  error
	mintErrs    []error
	revokeErr   error

	registered []string
	exchanged  []string
	refreshed  []string
	revoked    []string
	minted     []string
	requests   []cal.EmbedRequest
}

func (f *calFake) Register(_ context.Context, redirectURI string) (string, error) {
	f.registered = append(f.registered, redirectURI)

	return "client-" + strconv.Itoa(len(f.registered)), nil
}

func (f *calFake) AuthorizeURL(clientID, redirectURI, state, verifier string) string {
	return calTestURL + "/oauth/authorize?" + url.Values{
		"client_id":    {clientID},
		"redirect_uri": {redirectURI},
		"state":        {state},
		"verifier":     {verifier},
	}.Encode()
}

func (f *calFake) Exchange(_ context.Context, clientID, redirectURI, code, verifier string) (cal.Tokens, error) {
	f.exchanged = append(f.exchanged, clientID+" "+redirectURI+" "+code+" "+verifier)

	return f.exchange, f.exchangeErr
}

func (f *calFake) Refresh(_ context.Context, clientID string, refreshToken secret.String) (cal.Tokens, error) {
	f.refreshed = append(f.refreshed, clientID+" "+refreshToken.Reveal())

	if f.refreshErr != nil {
		return cal.Tokens{}, f.refreshErr
	}

	next := f.refresh[0]
	f.refresh = f.refresh[1:]

	return next, nil
}

func (f *calFake) Revoke(_ context.Context, clientID string, refreshToken secret.String) error {
	f.revoked = append(f.revoked, clientID+" "+refreshToken.Reveal())

	return f.revokeErr
}

func (f *calFake) Mint(_ context.Context, accessToken secret.String, request cal.EmbedRequest) (domain.CalEmbed, error) {
	f.minted = append(f.minted, accessToken.Reveal())
	f.requests = append(f.requests, request)

	if len(f.mintErrs) > 0 {
		err := f.mintErrs[0]
		f.mintErrs = f.mintErrs[1:]

		if err != nil {
			return domain.CalEmbed{}, err
		}
	}

	return domain.CalEmbed{URL: calTestURL + "/embed/event#token=t", ExpiresAt: fixedNow.Add(time.Hour)}, nil
}

func newCalService(store *calStore, mailboxes calMailboxes, client *calFake) *CalService {
	return NewCalService(store, mailboxes, boundSealer{}, client, CalConfig{
		URL:         calTestURL,
		RedirectURL: calTestRedirect,
		Origin:      calTestOrigin,
	}, fixedClock)
}

func connectionFor(userID uuid.UUID, expiresAt time.Time) domain.CalConnection {
	return domain.CalConnection{
		UserID:                 userID,
		ClientID:               "client-1",
		RefreshTokenCiphertext: calSecretContext(userID, columnRefreshToken) + "|refresh-1",
		AccessTokenCiphertext:  new(calSecretContext(userID, columnAccessToken) + "|access-1"),
		AccessTokenExpiresAt:   &expiresAt,
		Scope:                  cal.Scope,
		CreatedAt:              fixedNow,
	}
}

func TestCalStartConnect(t *testing.T) {
	client := &calFake{}
	service := newCalService(&calStore{rows: map[uuid.UUID]domain.CalConnection{}}, calMailboxes{}, client)

	start, err := service.StartConnect(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(client.registered) != 1 || client.registered[0] != calTestRedirect {
		t.Fatalf("registered %v, want one client for %s", client.registered, calTestRedirect)
	}

	pending := start.Pending
	if pending.State == "" || len(pending.Verifier) < 43 || pending.ClientID != "client-1" {
		t.Fatalf("pending = %+v", pending)
	}

	authorize, err := url.Parse(start.URL)
	if err != nil {
		t.Fatal(err)
	}

	query := authorize.Query()
	if query.Get("state") != pending.State || query.Get("verifier") != pending.Verifier || query.Get("client_id") != "client-1" {
		t.Fatalf("authorize URL %s does not carry the pending state", start.URL)
	}

	disabled := NewCalService(&calStore{}, calMailboxes{}, boundSealer{}, nil, CalConfig{}, fixedClock)

	if _, err := disabled.StartConnect(t.Context()); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("start without CAL_URL = %v, want not found", err)
	}
}

func TestCalFinishConnect(t *testing.T) {
	user := users.User{ID: uuid.New()}
	pending := CalPending{State: "state", Verifier: "verifier", ClientID: "client-2"}
	granted := cal.Tokens{
		AccessToken:  secret.New("access-2"),
		RefreshToken: secret.New("refresh-2"),
		ExpiresIn:    time.Hour,
		Scope:        cal.Scope,
	}

	tests := []struct {
		name     string
		state    string
		pending  CalPending
		tokens   cal.Tokens
		existing bool
		want     error
		saved    bool
		revoked  []string
	}{
		{name: "state mismatch", state: "other", pending: pending, tokens: granted, want: session.ErrInvalidState},
		{name: "no pending cookie", state: "state", tokens: granted, want: session.ErrInvalidState},
		{
			name:    "scope not granted",
			state:   "state",
			pending: pending,
			tokens:  cal.Tokens{AccessToken: secret.New("a"), RefreshToken: secret.New("r"), Scope: "cal:read"},
			want:    ErrCalScopes,
			revoked: []string{"client-2 r"},
		},
		{
			name:    "no refresh token",
			state:   "state",
			pending: pending,
			tokens:  cal.Tokens{AccessToken: secret.New("a"), Scope: cal.Scope},
			want:    errors.New("cal returned no refresh token"),
		},
		{name: "connects", state: "state", pending: pending, tokens: granted, saved: true},
		{
			name:     "reconnect revokes the previous grant",
			state:    "state",
			pending:  pending,
			tokens:   granted,
			existing: true,
			saved:    true,
			revoked:  []string{"client-1 refresh-1"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &calStore{rows: map[uuid.UUID]domain.CalConnection{}}

			if test.existing {
				store.rows[user.ID] = connectionFor(user.ID, fixedNow.Add(time.Hour))
			}

			client := &calFake{exchange: test.tokens}
			service := newCalService(store, calMailboxes{}, client)

			err := service.FinishConnect(t.Context(), user, CalConnectCallback{Code: "code", State: test.state, Pending: test.pending})

			switch {
			case test.want == nil && err != nil:
				t.Fatalf("finish = %v", err)
			case test.want != nil && (err == nil || (!errors.Is(err, test.want) && err.Error() != test.want.Error())):
				t.Fatalf("finish = %v, want %v", err, test.want)
			}

			if strings.Join(client.revoked, ",") != strings.Join(test.revoked, ",") {
				t.Fatalf("revoked %v, want %v", client.revoked, test.revoked)
			}

			if !test.saved {
				return
			}

			if client.exchanged[0] != "client-2 "+calTestRedirect+" code verifier" {
				t.Fatalf("exchanged %v", client.exchanged)
			}

			row := store.rows[user.ID]
			refresh, err := boundSealer{}.DecryptBound(row.RefreshTokenCiphertext, "cal_connections/"+user.ID.String()+"/refresh_token")

			if err != nil || refresh != "refresh-2" || row.ClientID != "client-2" {
				t.Fatalf("stored %+v (%v)", row, err)
			}

			if row.AccessTokenExpiresAt == nil || !row.AccessTokenExpiresAt.Equal(fixedNow.Add(time.Hour)) {
				t.Fatalf("access token expires at %v, want an hour from now", row.AccessTokenExpiresAt)
			}
		})
	}
}

func TestCalEmbed(t *testing.T) {
	user := users.User{ID: uuid.New()}
	other := users.User{ID: uuid.New()}
	mailboxID := uuid.New()
	foreignID := uuid.New()
	mailboxes := calMailboxes{rows: []domain.Mailbox{
		{ID: mailboxID, UserID: user.ID, Email: "ada@example.com"},
		{ID: foreignID, UserID: other.ID, Email: "grace@example.com"},
	}}
	rotated := cal.Tokens{AccessToken: secret.New("access-2"), RefreshToken: secret.New("refresh-2"), ExpiresIn: time.Hour, Scope: cal.Scope}
	unrotated := cal.Tokens{AccessToken: secret.New("access-2"), ExpiresIn: time.Hour, Scope: cal.Scope}

	tests := []struct {
		name        string
		connected   bool
		expiresIn   time.Duration
		mailbox     uuid.UUID
		refresh     []cal.Tokens
		refreshErr  error
		mintErrs    []error
		want        error
		minted      []string
		refreshed   int
		refreshKept string
		dropped     bool
	}{
		{name: "fresh token is used as is", connected: true, expiresIn: 5 * time.Minute, mailbox: mailboxID, minted: []string{"access-1"}, refreshKept: "refresh-1"},
		{
			name:        "token expiring within a minute is refreshed and the refresh token rotated",
			connected:   true,
			expiresIn:   30 * time.Second,
			mailbox:     mailboxID,
			refresh:     []cal.Tokens{rotated},
			minted:      []string{"access-2"},
			refreshed:   1,
			refreshKept: "refresh-2",
		},
		{
			name:        "refresh without a new refresh token keeps the old one",
			connected:   true,
			expiresIn:   -time.Minute,
			mailbox:     mailboxID,
			refresh:     []cal.Tokens{unrotated},
			minted:      []string{"access-2"},
			refreshed:   1,
			refreshKept: "refresh-1",
		},
		{
			name:       "rejected refresh token deletes the connection",
			connected:  true,
			expiresIn:  -time.Minute,
			mailbox:    mailboxID,
			refreshErr: cal.ErrInvalidGrant,
			want:       errs.ErrConflict,
			refreshed:  1,
			dropped:    true,
		},
		{
			name:        "event cal does not know",
			connected:   true,
			expiresIn:   time.Hour,
			mailbox:     mailboxID,
			mintErrs:    []error{cal.ErrNotFound},
			want:        errs.ErrNotFound,
			minted:      []string{"access-1"},
			refreshKept: "refresh-1",
		},
		{
			name:        "access token cal rejects is refreshed once",
			connected:   true,
			expiresIn:   time.Hour,
			mailbox:     mailboxID,
			refresh:     []cal.Tokens{rotated},
			mintErrs:    []error{cal.ErrUnauthorized, nil},
			minted:      []string{"access-1", "access-2"},
			refreshed:   1,
			refreshKept: "refresh-2",
		},
		{
			name:      "access token rejected after a refresh deletes the connection",
			connected: true,
			expiresIn: time.Hour,
			mailbox:   mailboxID,
			refresh:   []cal.Tokens{rotated},
			mintErrs:  []error{cal.ErrUnauthorized, cal.ErrUnauthorized},
			want:      errs.ErrConflict,
			minted:    []string{"access-1", "access-2"},
			refreshed: 1,
			dropped:   true,
		},
		{name: "another user's mailbox", connected: true, expiresIn: time.Hour, mailbox: foreignID, want: errs.ErrNotFound, refreshKept: "refresh-1"},
		{name: "not connected", mailbox: mailboxID, want: errs.ErrNotFound},
		{
			name:        "cal is down",
			connected:   true,
			expiresIn:   time.Hour,
			mailbox:     mailboxID,
			mintErrs:    []error{cal.ErrUnavailable},
			want:        errs.ErrUnavailable,
			minted:      []string{"access-1"},
			refreshKept: "refresh-1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &calStore{rows: map[uuid.UUID]domain.CalConnection{}}

			if test.connected {
				store.rows[user.ID] = connectionFor(user.ID, fixedNow.Add(test.expiresIn))
			}

			client := &calFake{refresh: test.refresh, refreshErr: test.refreshErr, mintErrs: test.mintErrs}
			service := newCalService(store, mailboxes, client)
			start := fixedNow.Add(24 * time.Hour)

			embed, err := service.Embed(t.Context(), user, CalEmbedRequest{ICalUID: "uid@google.com", Start: start, MailboxID: test.mailbox})

			if test.want == nil && (err != nil || embed.URL == "") {
				t.Fatalf("embed = %+v, %v", embed, err)
			}

			if test.want != nil && !errors.Is(err, test.want) {
				t.Fatalf("embed error = %v, want %v", err, test.want)
			}

			if strings.Join(client.minted, ",") != strings.Join(test.minted, ",") {
				t.Fatalf("minted with %v, want %v", client.minted, test.minted)
			}

			if len(client.refreshed) != test.refreshed {
				t.Fatalf("refreshed %v, want %d refreshes", client.refreshed, test.refreshed)
			}

			for _, request := range client.requests {
				if request.AccountEmail != "ada@example.com" || request.Origin != calTestOrigin || request.ICalUID != "uid@google.com" || !request.Start.Equal(start) {
					t.Fatalf("mint request = %+v", request)
				}
			}

			row, connected := store.rows[user.ID]
			if test.dropped == connected && test.connected {
				t.Fatalf("connection kept = %v, want dropped = %v", connected, test.dropped)
			}

			if test.refreshKept == "" {
				return
			}

			refresh, err := boundSealer{}.DecryptBound(row.RefreshTokenCiphertext, calSecretContext(user.ID, columnRefreshToken))
			if err != nil || refresh != test.refreshKept {
				t.Fatalf("stored refresh token %q (%v), want %q", refresh, err, test.refreshKept)
			}
		})
	}
}

func TestCalDisconnect(t *testing.T) {
	user := users.User{ID: uuid.New()}

	for _, revokeErr := range []error{nil, cal.ErrUnavailable} {
		store := &calStore{rows: map[uuid.UUID]domain.CalConnection{user.ID: connectionFor(user.ID, fixedNow)}}
		client := &calFake{revokeErr: revokeErr}

		if err := newCalService(store, calMailboxes{}, client).Disconnect(t.Context(), user); err != nil {
			t.Fatalf("disconnect with revoke error %v = %v", revokeErr, err)
		}

		if len(client.revoked) != 1 || client.revoked[0] != "client-1 refresh-1" || len(store.rows) != 0 {
			t.Fatalf("revoked %v, rows %v; want the grant revoked and the connection deleted", client.revoked, store.rows)
		}
	}

	if err := newCalService(&calStore{rows: map[uuid.UUID]domain.CalConnection{}}, calMailboxes{}, &calFake{}).Disconnect(t.Context(), user); err != nil {
		t.Fatalf("disconnect when not connected = %v", err)
	}
}

func TestCalRevokeAll(t *testing.T) {
	user := users.User{ID: uuid.New()}
	store := &calStore{rows: map[uuid.UUID]domain.CalConnection{user.ID: connectionFor(user.ID, fixedNow)}}
	client := &calFake{}

	if err := newCalService(store, calMailboxes{}, client).RevokeAll(t.Context(), user.ID); err != nil {
		t.Fatal(err)
	}

	if len(client.revoked) != 1 || len(store.rows) != 1 {
		t.Fatalf("revoked %v rows %d; want a revoke and the row left for the cascade", client.revoked, len(store.rows))
	}
}
