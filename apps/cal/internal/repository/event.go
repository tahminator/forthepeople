package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type EventRepository interface {
	Range(ctx context.Context, userID uuid.UUID, query domain.EventQuery) ([]domain.Event, error)
	Find(ctx context.Context, userID, id uuid.UUID) (domain.Event, error)
	FindByICalUID(ctx context.Context, userID uuid.UUID, icalUID string) ([]domain.ICalEvent, error)
	Upsert(ctx context.Context, userID, accountID, calendarID uuid.UUID, events []domain.EventData) ([]domain.Event, error)
	DeleteExternal(ctx context.Context, userID, calendarID uuid.UUID, externalIDs []string) error
	DeleteOutside(ctx context.Context, userID, calendarID uuid.UUID, keepExternalIDs []string, windowStart, windowEnd time.Time) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	Attendees(ctx context.Context, userID uuid.UUID, query string, limit int) ([]domain.Contact, error)
	Search(ctx context.Context, userID uuid.UUID, query domain.EventSearchQuery) ([]domain.Event, error)
}
