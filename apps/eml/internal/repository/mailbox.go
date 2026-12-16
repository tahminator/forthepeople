package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type MailboxRepository interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.Mailbox, error)
	Find(ctx context.Context, userID, id uuid.UUID) (domain.Mailbox, error)
	FindByEmail(ctx context.Context, userID uuid.UUID, email string) (domain.Mailbox, error)
	Create(ctx context.Context, userID uuid.UUID, mailbox domain.NewMailbox, limit int) (domain.Mailbox, error)
	Update(ctx context.Context, userID, id uuid.UUID, update domain.MailboxUpdate) (domain.Mailbox, error)
	Reorder(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) error
	Reconnect(ctx context.Context, userID, id uuid.UUID, credentials domain.MailboxCredentials) (domain.Mailbox, error)
	SetDefault(ctx context.Context, userID uuid.UUID, id *uuid.UUID) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	SetSyncResult(ctx context.Context, userID, id uuid.UUID, result domain.SyncResult) error
	ListSyncable(ctx context.Context, termsAcceptedSince time.Time) ([]domain.Mailbox, error)
}
