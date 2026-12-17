package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/token"
	"github.com/tahminator/forthepeople/internal/users"
)

const columnRefreshToken = "refresh_token"

var (
	ErrGoogleScopes     = fmt.Errorf("%w: allow cal to see and edit your calendars to add this account", errs.ErrNotAllowed)
	ErrGoogleUnverified = fmt.Errorf("%w: google has not verified this email address", errs.ErrNotAllowed)
	ErrAdminPolicy      = fmt.Errorf("%w: workspace admin blocks cal. ask them to allow it", errs.ErrNotAllowed)
)

type Sealer interface {
	EncryptBound(plaintext string, context string) string
	DecryptBound(encoded string, context string) (string, error)
}

type AccountSyncStarter interface {
	SyncInBackground(userID, accountID uuid.UUID)
}

type GoogleAccountStart struct {
	Pending session.PendingLogin
	URL     string
}

type GoogleAccountCallback struct {
	Code    string
	State   string
	Pending session.PendingLogin
}

type AccountPatch struct {
	DisplayName *string
	Color       *domain.AccountColor
	Position    *int
	Notify      *bool
	Default     bool
}

type AccountService struct {
	accounts repository.AccountRepository
	sealer   Sealer
	google   calendar.GoogleAuthorizer
	provider calendar.Provider
	syncer   AccountSyncStarter
	newID    func() uuid.UUID
}

func NewAccountService(
	accounts repository.AccountRepository,
	sealer Sealer,
	google calendar.GoogleAuthorizer,
	provider calendar.Provider,
	syncer AccountSyncStarter,
) *AccountService {
	return &AccountService{
		accounts: accounts,
		sealer:   sealer,
		google:   google,
		provider: provider,
		syncer:   syncer,
		newID:    uuid.NewV7,
	}
}

func (s *AccountService) List(ctx context.Context, user users.User) ([]domain.Account, error) {
	return s.accounts.List(ctx, user.ID)
}

func (s *AccountService) Find(ctx context.Context, user users.User, id uuid.UUID) (domain.Account, error) {
	return s.accounts.Find(ctx, user.ID, id)
}

func (s *AccountService) StartGoogle(ctx context.Context, user users.User, reconnect *uuid.UUID, loginHint string) (GoogleAccountStart, error) {
	if reconnect != nil {
		account, err := s.accounts.Find(ctx, user.ID, *reconnect)
		if err != nil {
			return GoogleAccountStart{}, err
		}

		if loginHint == "" {
			loginHint = account.Email
		}
	} else {
		existing, err := s.accounts.List(ctx, user.ID)
		if err != nil {
			return GoogleAccountStart{}, err
		}

		if len(existing) >= domain.AccountLimit {
			return GoogleAccountStart{}, domain.ErrAccountLimit
		}
	}

	pending := session.PendingLogin{
		State:    token.Random(),
		Nonce:    token.Random(),
		Verifier: oauth2.GenerateVerifier(),
	}

	return GoogleAccountStart{
		Pending: pending,
		URL:     s.google.AuthCodeURL(pending.State, pending.Nonce, pending.Verifier, loginHint),
	}, nil
}

func (s *AccountService) FinishGoogle(ctx context.Context, user users.User, callback GoogleAccountCallback) (domain.Account, error) {
	if callback.Pending.State == "" || callback.State != callback.Pending.State {
		return domain.Account{}, session.ErrInvalidState
	}

	grant, err := s.google.Exchange(ctx, callback.Code, callback.Pending.Verifier, callback.Pending.Nonce)
	if err != nil {
		return domain.Account{}, mapGoogleAccountError(err)
	}

	if !grant.EmailVerified {
		s.revokeToken(ctx, grant.RefreshToken)

		return domain.Account{}, ErrGoogleUnverified
	}

	if grant.RefreshToken.Reveal() == "" || !hasRequiredScopes(grant.Scopes, s.google.RequiredScopes()) {
		s.revokeToken(ctx, grant.RefreshToken)

		return domain.Account{}, ErrGoogleScopes
	}

	if _, err := s.provider.Verify(ctx, calendar.Credentials{Email: grant.Email, RefreshToken: grant.RefreshToken}); err != nil {
		s.revokeToken(ctx, grant.RefreshToken)

		return domain.Account{}, mapGoogleAccountError(err)
	}

	saved, err := s.upsertGoogleAccount(ctx, user, grant)
	if err != nil {
		s.revokeToken(ctx, grant.RefreshToken)

		return domain.Account{}, err
	}

	if s.syncer != nil {
		s.syncer.SyncInBackground(user.ID, saved.ID)
	}

	return saved, nil
}

func (s *AccountService) upsertGoogleAccount(ctx context.Context, user users.User, grant calendar.GoogleGrant) (domain.Account, error) {
	existing, err := s.accounts.FindByEmail(ctx, user.ID, grant.Email)

	switch {
	case err == nil:
		ciphertext := s.sealer.EncryptBound(grant.RefreshToken.Reveal(), refreshTokenContext(user.ID, existing.ID))

		return s.accounts.Reconnect(ctx, user.ID, existing.ID, domain.AccountCredentials{
			GoogleSub:              grant.Subject,
			GoogleHostedDomain:     grant.HostedDomain,
			RefreshTokenCiphertext: ciphertext,
		})
	case !errors.Is(err, errs.ErrNotFound):
		return domain.Account{}, err
	}

	list, err := s.accounts.List(ctx, user.ID)
	if err != nil {
		return domain.Account{}, err
	}

	id := s.newID()
	ciphertext := s.sealer.EncryptBound(grant.RefreshToken.Reveal(), refreshTokenContext(user.ID, id))

	return s.accounts.Create(ctx, user.ID, domain.NewAccount{
		ID:          id,
		Email:       grant.Email,
		Color:       pickAccountColor(list),
		Credentials: domain.AccountCredentials{GoogleSub: grant.Subject, GoogleHostedDomain: grant.HostedDomain, RefreshTokenCiphertext: ciphertext},
	}, domain.AccountLimit)
}

func (s *AccountService) Update(ctx context.Context, user users.User, id uuid.UUID, patch AccountPatch) (domain.Account, error) {
	update := domain.AccountUpdate{
		Color:    patch.Color,
		Position: patch.Position,
		Notify:   patch.Notify,
	}

	if patch.DisplayName != nil {
		trimmed := strings.TrimSpace(*patch.DisplayName)
		update.DisplayName = &trimmed
	}

	if update.Color != nil && !update.Color.Valid() {
		return domain.Account{}, fmt.Errorf("%w: unknown account color", errs.ErrInvalid)
	}

	account, err := s.accounts.Update(ctx, user.ID, id, update)
	if err != nil {
		return domain.Account{}, err
	}

	if !patch.Default {
		return account, nil
	}

	if err := s.accounts.SetDefault(ctx, user.ID, &id); err != nil {
		return domain.Account{}, err
	}

	return s.accounts.Find(ctx, user.ID, id)
}

func (s *AccountService) Remove(ctx context.Context, user users.User, id uuid.UUID) error {
	account, err := s.accounts.Find(ctx, user.ID, id)
	if err != nil {
		return err
	}

	s.revoke(ctx, account)

	if err := s.accounts.Delete(ctx, user.ID, id); err != nil {
		return err
	}

	if !account.IsDefault {
		return nil
	}

	remaining, err := s.accounts.List(ctx, user.ID)
	if err != nil {
		return err
	}

	if len(remaining) == 0 {
		return nil
	}

	return s.accounts.SetDefault(ctx, user.ID, &remaining[0].ID)
}

func (s *AccountService) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	accounts, err := s.accounts.List(ctx, userID)
	if err != nil {
		return err
	}

	for _, account := range accounts {
		s.revoke(ctx, account)
	}

	return nil
}

func (s *AccountService) revoke(ctx context.Context, account domain.Account) {
	if account.RefreshTokenCiphertext == nil {
		return
	}

	plaintext, err := s.sealer.DecryptBound(*account.RefreshTokenCiphertext, refreshTokenContext(account.UserID, account.ID))
	if err != nil {
		slog.WarnContext(ctx, "decrypt refresh token for revoke", "account", account.ID, "err", err)

		return
	}

	s.revokeToken(ctx, secret.New(plaintext))
}

func (s *AccountService) revokeToken(ctx context.Context, refreshToken secret.String) {
	if refreshToken.Reveal() == "" {
		return
	}

	if err := s.google.Revoke(ctx, refreshToken); err != nil {
		slog.WarnContext(ctx, "revoke google grant", "err", err)
	}
}

func mapGoogleAccountError(err error) error {
	switch {
	case errors.Is(err, calendar.ErrAdminPolicy):
		return ErrAdminPolicy
	case errors.Is(err, calendar.ErrReauthRequired):
		return ErrGoogleScopes
	case errors.Is(err, calendar.ErrUnavailable):
		return fmt.Errorf("%w: %s", errs.ErrUnavailable, unavailableMessage)
	default:
		return err
	}
}

func hasRequiredScopes(granted, required []string) bool {
	for _, scope := range required {
		if !slices.Contains(granted, scope) {
			return false
		}
	}

	return true
}

func pickAccountColor(existing []domain.Account) domain.AccountColor {
	used := make(map[domain.AccountColor]bool, len(existing))

	for _, account := range existing {
		used[account.Color] = true
	}

	for _, color := range domain.AccountColors() {
		if !used[color] {
			return color
		}
	}

	colors := domain.AccountColors()

	return colors[len(existing)%len(colors)]
}

func refreshTokenContext(userID, accountID uuid.UUID) string {
	return fmt.Sprintf("accounts/%s/%s/%s", userID, accountID, columnRefreshToken)
}
