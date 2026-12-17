package oauthserver

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/users"
)

type ClientStore interface {
	Find(ctx context.Context, id string) (Client, error)
	Create(ctx context.Context, client Client) error
	Upsert(ctx context.Context, client Client) error
	DeleteUnusedRegistered(ctx context.Context, createdBefore time.Time) error
}

type NewAuthorization struct {
	RequestTokenHash []byte
	ClientID         string
	RedirectURI      string
	Scope            string
	Resource         string
	State            *string
	CodeChallenge    string
	ExpiresAt        time.Time
}

type AuthorizationApproval struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	Scope         string
	GrantID       uuid.UUID
	CodeHash      []byte
	CodeExpiresAt time.Time
}

type AuthorizationStore interface {
	Create(ctx context.Context, authorization NewAuthorization) error
	FindPending(ctx context.Context, requestTokenHash []byte) (Authorization, error)
	Approve(ctx context.Context, approval AuthorizationApproval) error
	DeletePending(ctx context.Context, id uuid.UUID) error
	ConsumeCode(ctx context.Context, codeHash []byte) (Authorization, error)
	FindConsumedGrantID(ctx context.Context, codeHash []byte) (uuid.UUID, error)
	DeleteExpired(ctx context.Context) error
}

type GrantStore interface {
	Upsert(ctx context.Context, userID uuid.UUID, clientID, scope, resource string, expiresAt time.Time) (uuid.UUID, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Grant, int, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	TouchLastUsed(ctx context.Context, id uuid.UUID) error
}

type NewToken struct {
	GrantID   uuid.UUID
	UserID    uuid.UUID
	Kind      TokenKind
	TokenHash []byte
	Scope     string
	ExpiresAt time.Time
}

type AccessTokenRecord struct {
	User       users.User
	GrantID    uuid.UUID
	ClientID   string
	TokenScope string
	GrantScope string
	Resource   string
	ExpiresAt  time.Time
}

type RefreshTokenRecord struct {
	GrantID    uuid.UUID
	UserID     uuid.UUID
	ClientID   string
	TokenScope string
	GrantScope string
	Resource   string
}

type TokenOwner struct {
	GrantID  uuid.UUID
	ClientID string
	Kind     TokenKind
	Used     bool
}

type TokenStore interface {
	Create(ctx context.Context, tokens ...NewToken) error
	FindAccess(ctx context.Context, tokenHash []byte) (AccessTokenRecord, error)
	ConsumeRefresh(ctx context.Context, tokenHash []byte) (RefreshTokenRecord, error)
	FindOwner(ctx context.Context, tokenHash []byte) (TokenOwner, error)
	DeleteByHash(ctx context.Context, tokenHash []byte) error
	DeleteExpired(ctx context.Context) error
}
