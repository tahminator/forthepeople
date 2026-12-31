package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/token"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	desktopCodeTTL     = 2 * time.Minute
	desktopCodeContext = "desktop_sign_in"
)

var errRefusedCode = fmt.Errorf("%w: this sign-in expired or was not started by this app", errs.ErrInvalid)

type Login interface {
	BeginLogin() session.LoginStart
	CompleteLogin(ctx context.Context, callback session.LoginCallback) (string, error)
	ResolveSession(ctx context.Context, raw string) (users.User, error)
	SessionTTL() time.Duration
}

type DesktopService struct {
	login    Login
	sessions session.Store
	users    users.Store
	sealer   Sealer
	now      func() time.Time
}

type desktopCode struct {
	UserID    uuid.UUID `json:"userId"`
	Challenge string    `json:"challenge"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func NewDesktopService(login Login, sessions session.Store, userStore users.Store, sealer Sealer, now func() time.Time) *DesktopService {
	return &DesktopService{login: login, sessions: sessions, users: userStore, sealer: sealer, now: now}
}

func (s *DesktopService) Begin() session.LoginStart {
	return s.login.BeginLogin()
}

func (s *DesktopService) BrowserSessionTTL() time.Duration {
	return s.login.SessionTTL()
}

func (s *DesktopService) Complete(ctx context.Context, callback session.LoginCallback, challenge string) (code, browserSession string, err error) {
	browserSession, err = s.login.CompleteLogin(ctx, callback)
	if err != nil {
		return "", "", err
	}

	user, err := s.login.ResolveSession(ctx, browserSession)
	if err != nil {
		return "", "", fmt.Errorf("read the new session: %w", err)
	}

	plain, err := json.Marshal(desktopCode{UserID: user.ID, Challenge: challenge, ExpiresAt: s.now().Add(desktopCodeTTL)})
	if err != nil {
		return "", "", fmt.Errorf("write the desktop code: %w", err)
	}

	return s.sealer.EncryptBound(string(plain), desktopCodeContext), browserSession, nil
}

func (s *DesktopService) Exchange(ctx context.Context, sealed, verifier string) (secret.String, error) {
	plain, err := s.sealer.DecryptBound(sealed, desktopCodeContext)
	if err != nil {
		return secret.String{}, errRefusedCode
	}

	var code desktopCode

	if err := json.Unmarshal([]byte(plain), &code); err != nil {
		return secret.String{}, errRefusedCode
	}

	if !code.ExpiresAt.After(s.now()) || !oauth.VerifyS256(verifier, code.Challenge) {
		return secret.String{}, errRefusedCode
	}

	if _, err := s.users.FindByID(ctx, code.UserID); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return secret.String{}, errRefusedCode
		}

		return secret.String{}, fmt.Errorf("find user: %w", err)
	}

	raw := token.Random()

	if err := s.sessions.Create(ctx, code.UserID, token.Hash(raw), s.now().Add(s.login.SessionTTL())); err != nil {
		return secret.String{}, fmt.Errorf("create session: %w", err)
	}

	return secret.New(raw), nil
}
