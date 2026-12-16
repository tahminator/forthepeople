package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type NotificationRepository interface {
	Settings(ctx context.Context, userID uuid.UUID) (domain.NotificationSettings, error)
	SetShowPreviews(ctx context.Context, userID uuid.UUID, showPreviews bool) error
	SetMailboxNotify(ctx context.Context, userID, mailboxID uuid.UUID, notify bool) error
	ClaimNewMail(ctx context.Context, userID, mailboxID uuid.UUID) (domain.NewMailClaim, error)
	UnreadInboxThreads(ctx context.Context, userID uuid.UUID) (int, error)
}
