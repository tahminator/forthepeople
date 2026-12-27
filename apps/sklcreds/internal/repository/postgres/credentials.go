package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type CredentialRepository struct {
	pool *pgxpool.Pool
}

func NewCredentialRepository(pool *pgxpool.Pool) *CredentialRepository {
	return &CredentialRepository{pool: pool}
}

const findCredentials = `
SELECT
    user_id,
    email,
    password_ciphertext,
    totp_secret_ciphertext,
    totp_algorithm,
    totp_digits,
    totp_period_seconds,
    created_at,
    updated_at
FROM credentials
WHERE user_id = $1;
`

func (r *CredentialRepository) Find(ctx context.Context, userID uuid.UUID) (domain.Credentials, error) {
	rows, err := r.pool.Query(ctx, findCredentials, userID)
	if err != nil {
		return domain.Credentials{}, fmt.Errorf("find credentials: %w", err)
	}

	credentials, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Credentials])
	if err != nil {
		return domain.Credentials{}, pgkit.NotFound(err)
	}

	return credentials, nil
}

const upsertCredentials = `
INSERT INTO credentials (
    user_id,
    email,
    password_ciphertext,
    totp_secret_ciphertext,
    totp_algorithm,
    totp_digits,
    totp_period_seconds
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id) DO UPDATE SET
    email = EXCLUDED.email,
    password_ciphertext = EXCLUDED.password_ciphertext,
    totp_secret_ciphertext = EXCLUDED.totp_secret_ciphertext,
    totp_algorithm = EXCLUDED.totp_algorithm,
    totp_digits = EXCLUDED.totp_digits,
    totp_period_seconds = EXCLUDED.totp_period_seconds,
    updated_at = now()
RETURNING
    user_id,
    email,
    password_ciphertext,
    totp_secret_ciphertext,
    totp_algorithm,
    totp_digits,
    totp_period_seconds,
    created_at,
    updated_at;
`

func (r *CredentialRepository) Upsert(ctx context.Context, credentials domain.Credentials) (domain.Credentials, error) {
	rows, err := r.pool.Query(
		ctx,
		upsertCredentials,
		credentials.UserID,
		credentials.Email,
		credentials.PasswordCiphertext,
		credentials.TOTPSecretCiphertext,
		credentials.TOTPAlgorithm,
		credentials.TOTPDigits,
		credentials.TOTPPeriodSeconds,
	)
	if err != nil {
		return domain.Credentials{}, fmt.Errorf("upsert credentials: %w", err)
	}

	saved, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Credentials])
	if err != nil {
		return domain.Credentials{}, fmt.Errorf("upsert credentials: %w", err)
	}

	return saved, nil
}

const deleteCredentials = `
DELETE FROM credentials
WHERE user_id = $1;
`

func (r *CredentialRepository) Delete(ctx context.Context, userID uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, deleteCredentials, userID); err != nil {
		return fmt.Errorf("delete credentials: %w", err)
	}

	return nil
}
