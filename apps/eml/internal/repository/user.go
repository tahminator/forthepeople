package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	Upsert(ctx context.Context, email string) (domain.User, error)
	SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
	Count(ctx context.Context) (int, error)
	CountAdmins(ctx context.Context) (int, error)
	List(ctx context.Context, limit, offset int) ([]domain.User, int, error)
	Create(ctx context.Context, email string, isAdmin bool) (domain.User, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UserUpdate) (domain.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
	AcceptTerms(ctx context.Context, id uuid.UUID) (domain.User, error)
}
