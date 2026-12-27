package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

const readAppUsers = `
SELECT
    $1::text AS app,
    u.email,
    u.google_sub,
    u.name,
    u.is_admin
FROM users AS u
ORDER BY lower(u.email);
`

func ReadAppUsers(ctx context.Context, pool *pgxpool.Pool, app string) ([]domain.ImportedUser, error) {
	rows, err := pool.Query(ctx, readAppUsers, app)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}

	list, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.ImportedUser])
	if err != nil {
		return nil, fmt.Errorf("collect users: %w", err)
	}

	return list, nil
}
