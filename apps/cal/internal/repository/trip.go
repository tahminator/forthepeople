package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type TripRepository interface {
	Settings(ctx context.Context, userID uuid.UUID) (domain.TravelSettings, error)
	SetLeaveMinutes(ctx context.Context, userID uuid.UUID, minutes *int) error
	SetTravelMode(ctx context.Context, userID uuid.UUID, mode domain.TravelMode) error
	SetHomeAddress(ctx context.Context, userID uuid.UUID, address string) error
	Source(ctx context.Context, userID, eventID uuid.UUID) (domain.TripSource, error)
	SetOverride(ctx context.Context, userID, eventID uuid.UUID, mode *domain.TravelMode) error
	DueSources(ctx context.Context, now time.Time, horizon, stale time.Duration, limit int) ([]domain.TripSource, error)
	SaveRoute(ctx context.Context, userID, eventID uuid.UUID, route domain.TripRoute) error
	ClaimLeaveAlerts(ctx context.Context, now time.Time, late time.Duration) ([]domain.LeaveClaim, error)
}
