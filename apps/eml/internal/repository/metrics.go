package repository

import (
	"context"

	"github.com/tahminator/eml/internal/domain"
)

type MetricsRepository interface {
	Snapshot(ctx context.Context) (domain.MetricsSnapshot, error)
}
