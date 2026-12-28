package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type AuthorizationRepository struct {
	pool *pgxpool.Pool
}

func NewAuthorizationRepository(pool *pgxpool.Pool) *AuthorizationRepository {
	return &AuthorizationRepository{pool: pool}
}

const createAuthorization = `
INSERT INTO sso_authorizations (
    app,
    request_hash,
    code_hash,
    user_id,
    session_id,
    state,
    nonce,
    code_challenge,
    expires_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);
`

func (r *AuthorizationRepository) Create(ctx context.Context, a domain.NewAuthorization) error {
	_, err := r.pool.Exec(ctx, createAuthorization, a.App, a.RequestHash, a.CodeHash, a.UserID, a.SessionID, a.State, a.Nonce, a.CodeChallenge, a.ExpiresAt)
	if err != nil {
		return fmt.Errorf("create sso authorization: %w", err)
	}

	return nil
}

const findPendingAuthorization = `
SELECT
    a.id,
    a.app,
    a.user_id,
    a.session_id,
    a.state,
    a.nonce,
    a.code_challenge,
    a.expires_at
FROM sso_authorizations AS a
WHERE a.request_hash = $1
  AND a.expires_at > now();
`

func (r *AuthorizationRepository) FindPending(ctx context.Context, requestHash []byte) (domain.Authorization, error) {
	return r.findOne(ctx, findPendingAuthorization, requestHash)
}

const approveAuthorization = `
UPDATE sso_authorizations
SET request_hash = NULL,
    user_id      = $2,
    session_id   = $3,
    code_hash    = $4,
    expires_at   = $5
WHERE id = $1
  AND request_hash IS NOT NULL;
`

func (r *AuthorizationRepository) Approve(ctx context.Context, id uuid.UUID, signIn domain.SignIn, codeHash []byte, expiresAt time.Time) error {
	tag, err := r.pool.Exec(ctx, approveAuthorization, id, signIn.UserID, signIn.SessionID, codeHash, expiresAt)
	if err != nil {
		return fmt.Errorf("approve sso authorization: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const consumeAuthorizationCode = `
DELETE FROM sso_authorizations AS a
WHERE a.code_hash = $1
  AND a.expires_at > now()
RETURNING
    a.id,
    a.app,
    a.user_id,
    a.session_id,
    a.state,
    a.nonce,
    a.code_challenge,
    a.expires_at;
`

func (r *AuthorizationRepository) ConsumeCode(ctx context.Context, codeHash []byte) (domain.Authorization, error) {
	return r.findOne(ctx, consumeAuthorizationCode, codeHash)
}

const deleteExpiredAuthorizations = `
DELETE FROM sso_authorizations
WHERE expires_at <= now();
`

func (r *AuthorizationRepository) DeleteExpired(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, deleteExpiredAuthorizations)
	if err != nil {
		return fmt.Errorf("delete expired sso authorizations: %w", err)
	}

	return nil
}

func (r *AuthorizationRepository) findOne(ctx context.Context, query string, args ...any) (domain.Authorization, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.Authorization{}, fmt.Errorf("query sso authorization: %w", err)
	}

	authorization, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Authorization])
	if err != nil {
		return domain.Authorization{}, pgkit.NotFound(err)
	}

	return authorization, nil
}
