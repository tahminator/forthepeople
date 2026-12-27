package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type AppKeyRepository struct {
	pool *pgxpool.Pool
}

func NewAppKeyRepository(pool *pgxpool.Pool) *AppKeyRepository {
	return &AppKeyRepository{pool: pool}
}

const findAppKey = `
SELECT
    k.app,
    k.secret_key_ciphertext
FROM app_keys AS k
WHERE k.app = $1;
`

func (r *AppKeyRepository) Find(ctx context.Context, app string) (domain.AppKey, error) {
	rows, err := r.pool.Query(ctx, findAppKey, app)
	if err != nil {
		return domain.AppKey{}, fmt.Errorf("query app key: %w", err)
	}

	key, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.AppKey])
	if err != nil {
		return domain.AppKey{}, pgkit.NotFound(err)
	}

	return key, nil
}

const createAppKey = `
INSERT INTO app_keys (
    app,
    secret_key_ciphertext
)
VALUES ($1, $2)
ON CONFLICT (app) DO NOTHING;
`

func (r *AppKeyRepository) Create(ctx context.Context, key domain.AppKey) error {
	tag, err := r.pool.Exec(ctx, createAppKey, key.App, key.SecretKeyCiphertext)
	if err != nil {
		return fmt.Errorf("create app key: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrConflict
	}

	return nil
}
