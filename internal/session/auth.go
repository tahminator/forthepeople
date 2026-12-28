package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/token"
	"github.com/tahminator/forthepeople/internal/users"
)

const accessDenied = "access_denied"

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
	Error   string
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

	if callback.Error == accessDenied {
		return "", fmt.Errorf("%w: the sign-in was denied", errs.ErrNotAllowed)
	}

	sessionToken := token.Random()

	claims, err := s.identity.Exchange(ctx, callback.Code, callback.Pending.Verifier, callback.Pending.Nonce, Proof(sessionToken))
	if err != nil {
		return "", err
	}

	if !claims.EmailVerified {
		return "", fmt.Errorf("%w: email %s is not verified", errs.ErrNotAllowed, claims.Email)
	}

	user, err := s.account(ctx, claims)
	if err != nil {
		return "", err
	}

	if user.GoogleSub != nil && *user.GoogleSub != claims.Subject {
		return "", fmt.Errorf("%w: google account does not match %s", errs.ErrNotAllowed, claims.Email)
	}

	if err := s.users.SetGoogleSub(ctx, user.ID, claims.Subject, claims.Name); err != nil {
		return "", fmt.Errorf("store google subject: %w", err)
	}

	if claims.Access != nil && claims.Access.IsAdmin != user.IsAdmin {
		if err := s.users.SetAdmin(ctx, user.ID, claims.Access.IsAdmin); err != nil {
			return "", fmt.Errorf("store admin access: %w", err)
		}
	}

	if err := s.sessions.DeleteExpired(ctx); err != nil {
		return "", fmt.Errorf("delete expired sessions: %w", err)
	}

	err = s.sessions.Create(ctx, NewSession{
		UserID:        user.ID,
		TokenHash:     token.Hash(sessionToken),
		AuthSessionID: claims.SessionID,
		ExpiresAt:     s.now().Add(s.sessionTTL),
	})
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	return sessionToken, nil
}

func (s *AuthService) account(ctx context.Context, claims identity.Claims) (users.User, error) {
	if claims.Access != nil {
		user, err := s.users.Upsert(ctx, claims.Email)
		if err != nil {
			return users.User{}, fmt.Errorf("provision user: %w", err)
		}

		return user, nil
	}

	user, err := s.users.FindByEmail(ctx, claims.Email)
	if errors.Is(err, errs.ErrNotFound) {
		return users.User{}, fmt.Errorf("%w: %s is not on the allow-list", errs.ErrNotAllowed, claims.Email)
	}

	if err != nil {
		return users.User{}, fmt.Errorf("find user: %w", err)
	}

	return user, nil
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

	tokenHash := token.Hash(raw)

	found, err := s.sessions.FindValidByTokenHash(ctx, tokenHash)
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return fmt.Errorf("find session: %w", err)
	}

	if err := s.sessions.Delete(ctx, tokenHash); err != nil {
		return err
	}

	if found.AuthSessionID == nil {
		return nil
	}

	if err := s.identity.EndSession(ctx, Proof(raw)); err != nil {
		slog.WarnContext(ctx, "end the sign-in session", "err", err)
	}

	return nil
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
