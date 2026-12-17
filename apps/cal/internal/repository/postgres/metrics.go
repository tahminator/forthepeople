package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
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

const perUserSnapshot = `
SELECT
    u.email,
    (
        SELECT COUNT(*)
        FROM accounts AS a
        WHERE a.user_id = u.id
    ) AS accounts,
    (
        SELECT COUNT(*)
        FROM events AS e
        WHERE e.user_id = u.id
    ) AS events,
    (
        SELECT COUNT(*)
        FROM sessions AS s
        WHERE s.user_id = u.id
          AND s.expires_at > now()
    ) AS active_sessions,
    (
        SELECT COUNT(*)
        FROM push_subscriptions AS p
        WHERE p.user_id = u.id
    ) AS push_subscriptions
FROM users AS u
ORDER BY u.email;
`

func (r *MetricsRepository) Snapshot(ctx context.Context) (domain.MetricsSnapshot, error) {
	users, err := pgkit.Count(ctx, r.pool, countAllUsers)
	if err != nil {
		return domain.MetricsSnapshot{}, err
	}

	perUser, err := collect[domain.UserSnapshot](ctx, r.pool, perUserSnapshot)
	if err != nil {
		return domain.MetricsSnapshot{}, err
	}

	return domain.MetricsSnapshot{Users: users, PerUser: perUser}, nil
}

func collect[T any](ctx context.Context, pool *pgxpool.Pool, query string) ([]T, error) {
	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query snapshot: %w", err)
	}

	values, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if err != nil {
		return nil, fmt.Errorf("collect snapshot: %w", err)
	}

	return values, nil
}
