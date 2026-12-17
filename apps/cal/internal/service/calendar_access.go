package service

import (
	"context"
	"fmt"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/calendar/google"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/users"
)

type OpenAccount struct {
	Account     domain.Account
	Credentials calendar.Credentials
	Provider    calendar.Provider
}

type CalendarAccess struct {
	accounts repository.AccountRepository
	sealer   Sealer
	provider calendar.Provider
}

func NewCalendarAccess(accounts repository.AccountRepository, sealer Sealer, provider calendar.Provider) *CalendarAccess {
	return &CalendarAccess{accounts: accounts, sealer: sealer, provider: provider}
}

func (a *CalendarAccess) Open(ctx context.Context, user users.User, accountID uuid.UUID) (OpenAccount, error) {
	account, err := a.accounts.Find(ctx, user.ID, accountID)
	if err != nil {
		return OpenAccount{}, err
	}

	return a.For(account)
}

func (a *CalendarAccess) For(account domain.Account) (OpenAccount, error) {
	if account.RefreshTokenCiphertext == nil {
		return OpenAccount{}, fmt.Errorf("%w: account has no refresh token", errs.ErrReauthRequired)
	}

	token, err := a.sealer.DecryptBound(*account.RefreshTokenCiphertext, refreshTokenContext(account.UserID, account.ID))
	if err != nil {
		return OpenAccount{}, fmt.Errorf("decrypt refresh token: %w", err)
	}

	return OpenAccount{
		Account: account,
		Credentials: calendar.Credentials{
			Email:        account.Email,
			RefreshToken: secret.New(token),
		},
		Provider: a.provider,
	}, nil
}

func RecurrenceText(rule string) string {
	return google.RecurrenceText(rule)
}
