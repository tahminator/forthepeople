package repository

import (
	"context"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type MetricsRepository interface {
	Snapshot(ctx context.Context) (domain.MetricsSnapshot, error)
}
