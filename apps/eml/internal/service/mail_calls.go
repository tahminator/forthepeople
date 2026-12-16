package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
)

const (
	reauthMessage      = "Sign-in was rejected. Reconnect this mailbox."
	unavailableMessage = "The mail server could not be reached."
	failedMessage      = "Sync failed."
)

type MailOpener interface {
	Open(ctx context.Context, user domain.User, mailboxID uuid.UUID) (OpenMailbox, error)
	For(mailbox domain.Mailbox) (OpenMailbox, error)
}

func providerKind(kind domain.MailboxKind) metrics.ProviderKind {
	if kind == domain.MailboxKindGoogle {
		return metrics.ProviderKindGoogle
	}

	return metrics.ProviderKindIMAP
}

func callOutcome(err error) metrics.CallOutcome {
	if err != nil {
		return metrics.CallError
	}

	return metrics.CallSuccess
}

func isReauth(err error) bool {
	return errors.Is(err, mail.ErrReauthRequired) || errors.Is(err, mail.ErrAdminPolicy) || errors.Is(err, domain.ErrReauthRequired)
}

func recordProviderCall(recorder metrics.Recorder, open OpenMailbox, operation metrics.ProviderOperation, err error) {
	recorder.MailProviderRequested(providerKind(open.Mailbox.Kind), operation, callOutcome(err))
}

func providerFailure(ctx context.Context, mailboxes repository.MailboxRepository, open OpenMailbox, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, mail.ErrNotFound):
		return fmt.Errorf("%w: the message no longer exists on the mail server", domain.ErrNotFound)
	case isReauth(err):
		result := domain.SyncResult{Status: domain.MailboxStatusNeedsReauth, LastError: stringPtr(reauthMessage)}

		if setErr := mailboxes.SetSyncResult(ctx, open.Mailbox.UserID, open.Mailbox.ID, result); setErr != nil {
			slog.WarnContext(ctx, "mark mailbox needs reauth", "mailbox", open.Mailbox.ID, "err", setErr)
		}

		return fmt.Errorf("%w: reconnect this mailbox to continue", domain.ErrReauthRequired)
	case errors.Is(err, mail.ErrUnavailable):
		return fmt.Errorf("%w: %s", domain.ErrUnavailable, unavailableMessage)
	}

	return err
}

func stringPtr(value string) *string {
	return &value
}
