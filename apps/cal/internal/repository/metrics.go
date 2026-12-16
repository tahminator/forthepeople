package repository

import (
	"context"

	"github.com/tahminator/cal/internal/domain"
)

type MetricsRepository interface {
	Snapshot(ctx context.Context) (domain.MetricsSnapshot, error)
}
