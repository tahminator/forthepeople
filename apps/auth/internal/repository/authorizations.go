package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

type AuthorizationRepository interface {
	Create(ctx context.Context, authorization domain.NewAuthorization) error
	FindPending(ctx context.Context, requestHash []byte) (domain.Authorization, error)
	Approve(ctx context.Context, id uuid.UUID, signIn domain.SignIn, codeHash []byte, expiresAt time.Time) error
	ConsumeCode(ctx context.Context, codeHash []byte) (domain.Authorization, error)
	DeleteExpired(ctx context.Context) error
}
