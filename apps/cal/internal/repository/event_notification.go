package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type EventNotificationRepository interface {
	Settings(ctx context.Context, userID uuid.UUID) (domain.EventNotificationSettings, error)
	SetShowPreviews(ctx context.Context, userID uuid.UUID, showPreviews bool) error
	SetReminderMinutes(ctx context.Context, userID uuid.UUID, minutes *int) error
	SetAccountNotify(ctx context.Context, userID, accountID uuid.UUID, notify bool) error
	ClaimInvitations(ctx context.Context, userID, accountID uuid.UUID) (domain.InvitationClaim, error)
	PendingInvitationCount(ctx context.Context, userID uuid.UUID) (int, error)
	ClaimReminders(ctx context.Context, now time.Time, grace, late time.Duration) ([]domain.ReminderClaim, error)
}
