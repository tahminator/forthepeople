package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type MetricsRepository struct {
	pool *pgxpool.Pool
}

func NewMetricsRepository(pool *pgxpool.Pool) *MetricsRepository {
	return &MetricsRepository{pool: pool}
}

const countAllUsers = `
SELECT COUNT(*) AS count
FROM users;
`

const countPendingEvents = `
SELECT COUNT(*) AS count
FROM sso_events;
`

func (r *MetricsRepository) Snapshot(ctx context.Context) (domain.MetricsSnapshot, error) {
	users, err := pgkit.Count(ctx, r.pool, countAllUsers)
	if err != nil {
		return domain.MetricsSnapshot{}, err
	}

	pending, err := pgkit.Count(ctx, r.pool, countPendingEvents)
	if err != nil {
		return domain.MetricsSnapshot{}, err
	}

	return domain.MetricsSnapshot{Users: users, PendingEvents: pending}, nil
}
