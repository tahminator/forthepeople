package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/repository"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	expiryMargin   = 5 * time.Minute
	refreshTimeout = 20 * time.Second
)

var ErrStateMismatch = fmt.Errorf("%w: this Spotify sign-in was not started here", errs.ErrInvalid)

type Sealer interface {
	EncryptBound(plaintext string, context string) string
	DecryptBound(encoded string, context string) (string, error)
}

type OAuthClient interface {
	AuthorizeURL(state string, options ...oauth2.AuthCodeOption) string
	Exchange(ctx context.Context, code string, options ...oauth2.AuthCodeOption) (spotify.Tokens, error)
	Refresh(ctx context.Context, refresh secret.String) (spotify.Tokens, error)
}

type SpotifyAPI interface {
	Profile(ctx context.Context, token secret.String) (spotify.Profile, error)
	PlayerState(ctx context.Context, token secret.String) (*spotify.PlayerState, error)
}

type SignInRecorder interface {
	SignedInOnWeb(ctx context.Context, userID uuid.UUID, profile spotify.Profile) error
}

type ConnectStart struct {
	URL   string
	State string
}

type ConnectCallback struct {
	Code    string
	State   string
	Pending string
}

type SpotifyService struct {
	connections repository.ConnectionRepository
	sealer      Sealer
	oauth       OAuthClient
	api         SpotifyAPI
	people      SignInRecorder
	now         func() time.Time

	mu     sync.Mutex
	caches map[uuid.UUID]*tokenCache
}

type tokenCache struct {
	mu    sync.Mutex
	token domain.AccessToken
}

func NewSpotifyService(connections repository.ConnectionRepository, sealer Sealer, oauth OAuthClient, api SpotifyAPI, people SignInRecorder, now func() time.Time) *SpotifyService {
	return &SpotifyService{
		connections: connections,
		sealer:      sealer,
		oauth:       oauth,
		api:         api,
		people:      people,
		now:         now,
		caches:      map[uuid.UUID]*tokenCache{},
	}
}

func (s *SpotifyService) Connection(ctx context.Context, userID uuid.UUID) (domain.Connection, error) {
	connection, err := s.connections.Find(ctx, userID)
	if errors.Is(err, errs.ErrNotFound) {
		return domain.Connection{}, domain.ErrNotConnected
	}

	if err != nil {
		return domain.Connection{}, fmt.Errorf("find connection: %w", err)
	}

	return connection, nil
}

func (s *SpotifyService) StartConnect() ConnectStart {
	state := oauth2.GenerateVerifier()

	return ConnectStart{URL: s.oauth.AuthorizeURL(state), State: state}
}

func (s *SpotifyService) FinishConnect(ctx context.Context, userID uuid.UUID, callback ConnectCallback) error {
	if callback.Pending == "" || subtle.ConstantTimeCompare([]byte(callback.State), []byte(callback.Pending)) != 1 {
		return ErrStateMismatch
	}

	tokens, err := s.oauth.Exchange(ctx, callback.Code)
	if err != nil {
		return err
	}

	if tokens.Refresh.IsEmpty() {
		return fmt.Errorf("%w: Spotify sent no refresh token", errs.ErrUnavailable)
	}

	profile, err := s.api.Profile(ctx, tokens.Access)
	if err != nil {
		return err
	}

	cache := s.cache(userID)

	cache.mu.Lock()
	defer cache.mu.Unlock()

	_, err = s.connections.Upsert(ctx, domain.Connection{
		UserID:                 userID,
		SpotifyUserID:          profile.ID,
		DisplayName:            profile.Name(),
		RefreshTokenCiphertext: s.seal(userID, tokens.Refresh),
	})
	if err != nil {
		return fmt.Errorf("save connection: %w", err)
	}

	cache.token = domain.AccessToken{Value: tokens.Access, ExpiresAt: tokens.ExpiresAt}

	if err := s.people.SignedInOnWeb(ctx, userID, profile); err != nil {
		slog.WarnContext(ctx, "Spotify person not counted", "err", err)
	}

	return nil
}

func (s *SpotifyService) Disconnect(ctx context.Context, userID uuid.UUID) error {
	cache := s.cache(userID)

	cache.mu.Lock()
	defer cache.mu.Unlock()

	if err := s.connections.Delete(ctx, userID); err != nil {
		return fmt.Errorf("delete connection: %w", err)
	}

	cache.token = domain.AccessToken{}

	return nil
}

func (s *SpotifyService) AccessToken(ctx context.Context, userID uuid.UUID) (domain.AccessToken, error) {
	cache := s.cache(userID)

	cache.mu.Lock()
	defer cache.mu.Unlock()

	connection, err := s.Connection(ctx, userID)
	if err != nil {
		cache.token = domain.AccessToken{}

		return domain.AccessToken{}, err
	}

	if cache.token.ExpiresAt.After(s.now().Add(expiryMargin)) {
		return cache.token, nil
	}

	refreshCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), refreshTimeout)
	defer cancel()

	token, err := s.refresh(refreshCtx, connection)
	if err != nil {
		return domain.AccessToken{}, err
	}

	cache.token = token

	return token, nil
}

func (s *SpotifyService) Playback(ctx context.Context, userID uuid.UUID) (*domain.Playback, error) {
	token, err := s.AccessToken(ctx, userID)
	if err != nil {
		return nil, err
	}

	state, err := s.api.PlayerState(ctx, token.Value)
	if err != nil {
		return nil, err
	}

	if state == nil {
		return nil, nil
	}

	return &domain.Playback{
		Playing:       state.Playing,
		Track:         state.Item.Name,
		Artists:       artistNames(state.Item.Artists),
		Album:         state.Item.Album.Name,
		URI:           state.Item.URI,
		URL:           state.Item.ExternalURLs.Spotify,
		Progress:      time.Duration(state.ProgressMs) * time.Millisecond,
		Duration:      time.Duration(state.Item.DurationMs) * time.Millisecond,
		Device:        state.Device.Name,
		VolumePercent: state.Device.VolumePercent,
		Shuffle:       state.Shuffle,
		Repeat:        domain.RepeatMode(state.Repeat),
	}, nil
}

func (s *SpotifyService) refresh(ctx context.Context, connection domain.Connection) (domain.AccessToken, error) {
	refresh, err := s.sealer.DecryptBound(connection.RefreshTokenCiphertext, sealContext(connection.UserID))
	if err != nil {
		return domain.AccessToken{}, fmt.Errorf("open refresh token: %w", err)
	}

	tokens, err := s.oauth.Refresh(ctx, secret.New(refresh))
	if errors.Is(err, spotify.ErrRevoked) {
		if err := s.connections.DeleteRefreshToken(ctx, connection.UserID, connection.RefreshTokenCiphertext); err != nil {
			return domain.AccessToken{}, fmt.Errorf("forget revoked connection: %w", err)
		}

		return domain.AccessToken{}, domain.ErrNotConnected
	}

	if err != nil {
		return domain.AccessToken{}, err
	}

	if !tokens.Refresh.IsEmpty() && tokens.Refresh.Reveal() != refresh {
		err := s.connections.ReplaceRefreshToken(ctx, connection.UserID, connection.RefreshTokenCiphertext, s.seal(connection.UserID, tokens.Refresh))
		if err != nil {
			return domain.AccessToken{}, fmt.Errorf("save rotated refresh token: %w", err)
		}
	}

	return domain.AccessToken{Value: tokens.Access, ExpiresAt: tokens.ExpiresAt}, nil
}

func (s *SpotifyService) cache(userID uuid.UUID) *tokenCache {
	s.mu.Lock()
	defer s.mu.Unlock()

	cache, ok := s.caches[userID]
	if !ok {
		cache = &tokenCache{}
		s.caches[userID] = cache
	}

	return cache
}

func (s *SpotifyService) seal(userID uuid.UUID, refresh secret.String) string {
	return s.sealer.EncryptBound(refresh.Reveal(), sealContext(userID))
}

func sealContext(userID uuid.UUID) string {
	return fmt.Sprintf("spotify_connections/%s/refresh_token", userID)
}
