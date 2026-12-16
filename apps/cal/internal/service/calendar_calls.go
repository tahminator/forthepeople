package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
)

const (
	reauthMessage      = "Sign-in was rejected. Reconnect this account."
	unavailableMessage = "Google Calendar could not be reached."
	failedMessage      = "Sync failed."
)

type CalendarOpener interface {
	Open(ctx context.Context, user domain.User, accountID uuid.UUID) (OpenAccount, error)
	For(account domain.Account) (OpenAccount, error)
}

func callOutcome(err error) metrics.CallOutcome {
	if err != nil {
		return metrics.CallError
	}

	return metrics.CallSuccess
}

func isReauth(err error) bool {
	return errors.Is(err, calendar.ErrReauthRequired) || errors.Is(err, calendar.ErrAdminPolicy) || errors.Is(err, domain.ErrReauthRequired)
}

func recordProviderCall(recorder metrics.Recorder, operation metrics.ProviderOperation, err error) {
	recorder.CalendarProviderRequested(operation, callOutcome(err))
}

func providerFailure(ctx context.Context, accounts repository.AccountRepository, open OpenAccount, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, calendar.ErrNotFound):
		return fmt.Errorf("%w: this event no longer exists in Google Calendar", domain.ErrNotFound)
	case errors.Is(err, calendar.ErrForbidden):
		return fmt.Errorf("%w: Google Calendar does not allow this change", domain.ErrNotAllowed)
	case isReauth(err):
		result := domain.AccountSyncResult{Status: domain.AccountStatusNeedsReauth, LastError: new(reauthMessage)}

		if setErr := accounts.SetSyncResult(ctx, open.Account.UserID, open.Account.ID, result); setErr != nil {
			slog.WarnContext(ctx, "mark account needs reauth", "account", open.Account.ID, "err", setErr)
		}

		return fmt.Errorf("%w: reconnect this account to continue", domain.ErrReauthRequired)
	case errors.Is(err, calendar.ErrUnavailable):
		return fmt.Errorf("%w: %s", domain.ErrUnavailable, unavailableMessage)
	}

	return err
}
