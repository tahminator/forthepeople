package repository

import (
	"context"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

type AppKeyRepository interface {
	Find(ctx context.Context, app string) (domain.AppKey, error)
	Create(ctx context.Context, key domain.AppKey) error
}
