package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type CalConnectionRepository struct {
	pool *pgxpool.Pool
}

func NewCalConnectionRepository(pool *pgxpool.Pool) *CalConnectionRepository {
	return &CalConnectionRepository{pool: pool}
}

const findCalConnection = `
SELECT
    user_id,
    client_id,
    refresh_token_ciphertext,
    access_token_ciphertext,
    access_token_expires_at,
    scope,
    created_at,
    updated_at
FROM cal_connections
WHERE user_id = $1;
`

func (r *CalConnectionRepository) Find(ctx context.Context, userID uuid.UUID) (domain.CalConnection, error) {
	return r.one(ctx, findCalConnection, userID)
}

const saveCalConnection = `
INSERT INTO cal_connections (
    user_id,
    client_id,
    refresh_token_ciphertext,
    access_token_ciphertext,
    access_token_expires_at,
    scope
)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id) DO UPDATE
SET client_id                = EXCLUDED.client_id,
    refresh_token_ciphertext = EXCLUDED.refresh_token_ciphertext,
    access_token_ciphertext  = EXCLUDED.access_token_ciphertext,
    access_token_expires_at  = EXCLUDED.access_token_expires_at,
    scope                    = EXCLUDED.scope,
    created_at               = now(),
    updated_at               = now()
RETURNING
    user_id,
    client_id,
    refresh_token_ciphertext,
    access_token_ciphertext,
    access_token_expires_at,
    scope,
    created_at,
    updated_at;
`

func (r *CalConnectionRepository) Save(ctx context.Context, userID uuid.UUID, connection domain.NewCalConnection) (domain.CalConnection, error) {
	tokens := connection.Tokens

	return r.one(
		ctx,
		saveCalConnection,
		userID,
		connection.ClientID,
		tokens.RefreshTokenCiphertext,
		tokens.AccessTokenCiphertext,
		tokens.AccessTokenExpiresAt,
		tokens.Scope,
	)
}

const updateCalTokens = `
UPDATE cal_connections
SET refresh_token_ciphertext = $2,
    access_token_ciphertext  = $3,
    access_token_expires_at  = $4,
    scope                    = $5,
    updated_at               = now()
WHERE user_id = $1;
`

func (r *CalConnectionRepository) UpdateTokens(ctx context.Context, userID uuid.UUID, tokens domain.CalTokens) error {
	tag, err := r.pool.Exec(
		ctx,
		updateCalTokens,
		userID,
		tokens.RefreshTokenCiphertext,
		tokens.AccessTokenCiphertext,
		tokens.AccessTokenExpiresAt,
		tokens.Scope,
	)
	if err != nil {
		return fmt.Errorf("update cal tokens: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const deleteCalConnection = `
DELETE FROM cal_connections
WHERE user_id = $1;
`

func (r *CalConnectionRepository) Delete(ctx context.Context, userID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteCalConnection, userID)
	if err != nil {
		return fmt.Errorf("delete cal connection: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func (r *CalConnectionRepository) one(ctx context.Context, query string, args ...any) (domain.CalConnection, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.CalConnection{}, fmt.Errorf("query cal connection: %w", err)
	}

	connection, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.CalConnection])
	if err != nil {
		return domain.CalConnection{}, pgkit.NotFound(err)
	}

	return connection, nil
}
