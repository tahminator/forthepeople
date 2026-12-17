package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type CalendarRepository interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.Calendar, error)
	ListForAccount(ctx context.Context, userID, accountID uuid.UUID) ([]domain.Calendar, error)
	Find(ctx context.Context, userID, id uuid.UUID) (domain.Calendar, error)
	Upsert(ctx context.Context, userID, accountID uuid.UUID, calendars []domain.CalendarUpsert) ([]domain.Calendar, error)
	Update(ctx context.Context, userID, id uuid.UUID, update domain.CalendarUpdate) (domain.Calendar, error)
	SaveSyncState(ctx context.Context, userID, id uuid.UUID, state domain.CalendarSyncState) error
	ClearSyncToken(ctx context.Context, userID, id uuid.UUID) error
}
