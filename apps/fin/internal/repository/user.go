package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/internal/users"
)

type UserRepository interface {
	users.Store
	List(ctx context.Context, limit, offset int) ([]domain.UserOverview, int, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UserUpdate) (domain.UserOverview, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
