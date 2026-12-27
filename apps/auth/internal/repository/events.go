package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

type EventSender func(ctx context.Context, event domain.Event) (retryAt time.Time, failed bool)

type EventRepository interface {
	Create(ctx context.Context, events []domain.Event) ([]domain.Event, error)
	DueApps(ctx context.Context) ([]string, error)
	Deliver(ctx context.Context, app string, through *uuid.UUID, limit int, send EventSender) error
}
