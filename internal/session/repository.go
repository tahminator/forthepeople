package session

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/internal/pgkit"
)

type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{pool: pool}
}

const createSession = `
INSERT INTO sessions (
    user_id,
    token_hash,
    auth_session_id,
    expires_at
)
VALUES ($1, $2, $3, $4);
`

func (r *SessionRepository) Create(ctx context.Context, session NewSession) error {
	_, err := r.pool.Exec(ctx, createSession, session.UserID, session.TokenHash, session.AuthSessionID, session.ExpiresAt)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

const findValidSessionByTokenHash = `
SELECT
    s.id,
    s.user_id,
    s.token_hash,
    s.auth_session_id,
    s.created_at,
    s.expires_at
FROM sessions AS s
WHERE s.token_hash = $1
  AND s.expires_at > now();
`

func (r *SessionRepository) FindValidByTokenHash(ctx context.Context, tokenHash []byte) (Session, error) {
	rows, err := r.pool.Query(ctx, findValidSessionByTokenHash, tokenHash)
	if err != nil {
		return Session{}, fmt.Errorf("query session: %w", err)
	}

	session, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Session])
	if err != nil {
		return Session{}, pgkit.NotFound(err)
	}

	return session, nil
}

const deleteSession = `
DELETE FROM sessions
WHERE token_hash = $1;
`

func (r *SessionRepository) Delete(ctx context.Context, tokenHash []byte) error {
	_, err := r.pool.Exec(ctx, deleteSession, tokenHash)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

const deleteExpiredSessions = `
DELETE FROM sessions
WHERE expires_at <= now();
`

func (r *SessionRepository) DeleteExpired(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, deleteExpiredSessions)
	if err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}

	return nil
}

const deleteSessionByID = `
DELETE FROM sessions
WHERE id = $1;
`

func (r *SessionRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, deleteSessionByID, id)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

const deleteSessionsByAuthSession = `
DELETE FROM sessions
WHERE auth_session_id = $1;
`

func (r *SessionRepository) DeleteByAuthSession(ctx context.Context, authSessionID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, deleteSessionsByAuthSession, authSessionID)
	if err != nil {
		return fmt.Errorf("delete sessions by auth session: %w", err)
	}

	return nil
}
