package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/users"
)

type MemberRepository interface {
	Find(ctx context.Context, id uuid.UUID) (domain.Member, error)
	FindByEmail(ctx context.Context, email string) (domain.Member, error)
	List(ctx context.Context, apps []string, limit, offset int) ([]domain.Member, int, error)
	Create(ctx context.Context, email string, isAdmin bool) (users.User, error)
	Update(ctx context.Context, id uuid.UUID, email string, isAdmin bool) (users.User, error)
	Remove(ctx context.Context, id uuid.UUID, events []domain.Event) ([]domain.Event, error)
	CountAdmins(ctx context.Context) (int, error)
	Apply(ctx context.Context, change domain.AccessChange) ([]domain.Event, error)
	SetAccess(ctx context.Context, userID uuid.UUID, access domain.Access) error
	AddAccess(ctx context.Context, userID uuid.UUID, access domain.Access) error
	RemoveAccess(ctx context.Context, userID uuid.UUID, app string) error
}
