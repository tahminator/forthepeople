package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/token"
	"github.com/tahminator/forthepeople/internal/users"
)

var (
	ErrInvalidState    = errors.New("login state mismatch")
	ErrUnauthenticated = errors.New("unauthenticated")
)

type PendingLogin struct {
	State    string
	Nonce    string
	Verifier string
}

type LoginStart struct {
	Pending PendingLogin
	URL     string
}

type LoginCallback struct {
	Code    string
	State   string
	Pending PendingLogin
}

type AuthService struct {
	users      users.Store
	sessions   Store
	identity   identity.IdentityProvider
	recorder   telemetry.Recorder
	sessionTTL time.Duration
	now        func() time.Time
}

func NewAuthService(
	users users.Store,
	sessions Store,
	identityProvider identity.IdentityProvider,
	recorder telemetry.Recorder,
	sessionTTL time.Duration,
) *AuthService {
	return &AuthService{
		users:      users,
		sessions:   sessions,
		identity:   identityProvider,
		recorder:   recorder,
		sessionTTL: sessionTTL,
		now:        time.Now,
	}
}

func (s *AuthService) SessionTTL() time.Duration {
	return s.sessionTTL
}

func (s *AuthService) BeginLogin() LoginStart {
	pending := PendingLogin{
		State:    token.Random(),
		Nonce:    token.Random(),
		Verifier: oauth2.GenerateVerifier(),
	}

	return LoginStart{
		Pending: pending,
		URL:     s.identity.AuthCodeURL(pending.State, pending.Nonce, pending.Verifier),
	}
}

func (s *AuthService) CompleteLogin(ctx context.Context, callback LoginCallback) (string, error) {
	sessionToken, err := s.completeLogin(ctx, callback)

	s.recorder.LoginAttempted(loginOutcomeOf(err))

	return sessionToken, err
}

func (s *AuthService) completeLogin(ctx context.Context, callback LoginCallback) (string, error) {
	if callback.Pending.State == "" || callback.State != callback.Pending.State {
		return "", ErrInvalidState
	}

	claims, err := s.identity.Exchange(ctx, callback.Code, callback.Pending.Verifier, callback.Pending.Nonce)
	if err != nil {
		return "", err
	}

	if !claims.EmailVerified {
		return "", fmt.Errorf("%w: email %s is not verified", errs.ErrNotAllowed, claims.Email)
	}

	user, err := s.users.FindByEmail(ctx, claims.Email)
	if errors.Is(err, errs.ErrNotFound) {
		return "", fmt.Errorf("%w: %s is not on the allow-list", errs.ErrNotAllowed, claims.Email)
	}

	if err != nil {
		return "", fmt.Errorf("find user: %w", err)
	}

	if user.GoogleSub != nil && *user.GoogleSub != claims.Subject {
		return "", fmt.Errorf("%w: google account does not match %s", errs.ErrNotAllowed, claims.Email)
	}

	if err := s.users.SetGoogleSub(ctx, user.ID, claims.Subject, claims.Name); err != nil {
		return "", fmt.Errorf("store google subject: %w", err)
	}

	if err := s.sessions.DeleteExpired(ctx); err != nil {
		return "", fmt.Errorf("delete expired sessions: %w", err)
	}

	sessionToken := token.Random()

	if err := s.sessions.Create(ctx, user.ID, token.Hash(sessionToken), s.now().Add(s.sessionTTL)); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	return sessionToken, nil
}

func (s *AuthService) ResolveSession(ctx context.Context, raw string) (users.User, error) {
	if raw == "" {
		return users.User{}, ErrUnauthenticated
	}

	session, err := s.sessions.FindValidByTokenHash(ctx, token.Hash(raw))
	if errors.Is(err, errs.ErrNotFound) {
		return users.User{}, ErrUnauthenticated
	}

	if err != nil {
		return users.User{}, fmt.Errorf("find session: %w", err)
	}

	if !session.ExpiresAt.After(s.now()) {
		return users.User{}, ErrUnauthenticated
	}

	user, err := s.users.FindByID(ctx, session.UserID)
	if errors.Is(err, errs.ErrNotFound) {
		return users.User{}, ErrUnauthenticated
	}

	if err != nil {
		return users.User{}, fmt.Errorf("find user: %w", err)
	}

	return user, nil
}

func (s *AuthService) Logout(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}

	return s.sessions.Delete(ctx, token.Hash(raw))
}

func loginOutcomeOf(err error) telemetry.LoginOutcome {
	switch {
	case err == nil:
		return telemetry.LoginSuccess
	case errors.Is(err, ErrInvalidState):
		return telemetry.LoginInvalidState
	case errors.Is(err, errs.ErrNotAllowed):
		return telemetry.LoginNotAllowed
	}

	return telemetry.LoginError
}
