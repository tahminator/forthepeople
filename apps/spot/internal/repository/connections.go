package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
)

type ConnectionRepository interface {
	Find(ctx context.Context, userID uuid.UUID) (domain.Connection, error)
	Upsert(ctx context.Context, connection domain.Connection) (domain.Connection, error)
	ReplaceRefreshToken(ctx context.Context, userID uuid.UUID, previous, next string) error
	Delete(ctx context.Context, userID uuid.UUID) error
	DeleteRefreshToken(ctx context.Context, userID uuid.UUID, ciphertext string) error
}
