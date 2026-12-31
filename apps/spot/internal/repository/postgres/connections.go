package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type ConnectionRepository struct {
	pool *pgxpool.Pool
}

func NewConnectionRepository(pool *pgxpool.Pool) *ConnectionRepository {
	return &ConnectionRepository{pool: pool}
}

const findConnection = `
SELECT
    user_id,
    spotify_user_id,
    display_name,
    refresh_token_ciphertext,
    created_at,
    updated_at
FROM spotify_connections
WHERE user_id = $1;
`

func (r *ConnectionRepository) Find(ctx context.Context, userID uuid.UUID) (domain.Connection, error) {
	rows, err := r.pool.Query(ctx, findConnection, userID)
	if err != nil {
		return domain.Connection{}, fmt.Errorf("find connection: %w", err)
	}

	connection, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Connection])
	if err != nil {
		return domain.Connection{}, pgkit.NotFound(err)
	}

	return connection, nil
}

const upsertConnection = `
INSERT INTO spotify_connections (
    user_id,
    spotify_user_id,
    display_name,
    refresh_token_ciphertext
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id) DO UPDATE SET
    spotify_user_id = EXCLUDED.spotify_user_id,
    display_name = EXCLUDED.display_name,
    refresh_token_ciphertext = EXCLUDED.refresh_token_ciphertext,
    updated_at = now()
RETURNING
    user_id,
    spotify_user_id,
    display_name,
    refresh_token_ciphertext,
    created_at,
    updated_at;
`

func (r *ConnectionRepository) Upsert(ctx context.Context, connection domain.Connection) (domain.Connection, error) {
	rows, err := r.pool.Query(
		ctx,
		upsertConnection,
		connection.UserID,
		connection.SpotifyUserID,
		connection.DisplayName,
		connection.RefreshTokenCiphertext,
	)
	if err != nil {
		return domain.Connection{}, fmt.Errorf("upsert connection: %w", err)
	}

	saved, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Connection])
	if err != nil {
		return domain.Connection{}, fmt.Errorf("upsert connection: %w", err)
	}

	return saved, nil
}

const replaceRefreshToken = `
UPDATE spotify_connections
SET
    refresh_token_ciphertext = $3,
    updated_at = now()
WHERE user_id = $1
  AND refresh_token_ciphertext = $2;
`

func (r *ConnectionRepository) ReplaceRefreshToken(ctx context.Context, userID uuid.UUID, previous, next string) error {
	if _, err := r.pool.Exec(ctx, replaceRefreshToken, userID, previous, next); err != nil {
		return fmt.Errorf("replace refresh token: %w", err)
	}

	return nil
}

const deleteConnection = `
DELETE FROM spotify_connections
WHERE user_id = $1;
`

func (r *ConnectionRepository) Delete(ctx context.Context, userID uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, deleteConnection, userID); err != nil {
		return fmt.Errorf("delete connection: %w", err)
	}

	return nil
}

const deleteRefreshToken = `
DELETE FROM spotify_connections
WHERE user_id = $1
  AND refresh_token_ciphertext = $2;
`

func (r *ConnectionRepository) DeleteRefreshToken(ctx context.Context, userID uuid.UUID, ciphertext string) error {
	if _, err := r.pool.Exec(ctx, deleteRefreshToken, userID, ciphertext); err != nil {
		return fmt.Errorf("delete refresh token: %w", err)
	}

	return nil
}
