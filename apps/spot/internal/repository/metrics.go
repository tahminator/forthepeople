package repository

import (
	"context"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
)

type MetricsRepository interface {
	Snapshot(ctx context.Context) (domain.MetricsSnapshot, error)
}
