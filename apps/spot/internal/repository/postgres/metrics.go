package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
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
        FROM spotify_connections AS c
        WHERE c.user_id = u.id
    ) AS connections,
    (
        SELECT COUNT(*)
        FROM oauth_grants AS g
        WHERE g.user_id = u.id
          AND g.expires_at > now()
    ) AS connected_apps,
    (
        SELECT COUNT(*)
        FROM sessions AS s
        WHERE s.user_id = u.id
          AND s.expires_at > now()
    ) AS active_sessions
FROM users AS u
ORDER BY u.email;
`

func (r *MetricsRepository) Snapshot(ctx context.Context) (domain.MetricsSnapshot, error) {
	users, err := pgkit.Count(ctx, r.pool, countAllUsers)
	if err != nil {
		return domain.MetricsSnapshot{}, err
	}

	rows, err := r.pool.Query(ctx, perUserSnapshot)
	if err != nil {
		return domain.MetricsSnapshot{}, fmt.Errorf("query snapshot: %w", err)
	}

	perUser, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.UserSnapshot])
	if err != nil {
		return domain.MetricsSnapshot{}, fmt.Errorf("collect snapshot: %w", err)
	}

	return domain.MetricsSnapshot{Users: users, PerUser: perUser}, nil
}
