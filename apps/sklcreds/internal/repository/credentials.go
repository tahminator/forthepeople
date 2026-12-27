package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
)

type CredentialRepository interface {
	Find(ctx context.Context, userID uuid.UUID) (domain.Credentials, error)
	Upsert(ctx context.Context, credentials domain.Credentials) (domain.Credentials, error)
	Delete(ctx context.Context, userID uuid.UUID) error
}
