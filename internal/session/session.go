package session

import (
	"context"
	"time"
	"uuid"
)

type Session struct {
	ID            uuid.UUID  `db:"id"`
	UserID        uuid.UUID  `db:"user_id"`
	TokenHash     []byte     `db:"token_hash"`
	AuthSessionID *uuid.UUID `db:"auth_session_id"`
	CreatedAt     time.Time  `db:"created_at"`
	ExpiresAt     time.Time  `db:"expires_at"`
}

type NewSession struct {
	UserID        uuid.UUID
	TokenHash     []byte
	AuthSessionID *uuid.UUID
	ExpiresAt     time.Time
}

type Store interface {
	Create(ctx context.Context, session NewSession) error
	FindValidByTokenHash(ctx context.Context, tokenHash []byte) (Session, error)
	Delete(ctx context.Context, tokenHash []byte) error
	DeleteExpired(ctx context.Context) error
	DeleteByAuthSession(ctx context.Context, authSessionID uuid.UUID) error
}
