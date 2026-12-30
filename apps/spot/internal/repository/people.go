package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
)

type PeopleRepository interface {
	SeenOnWeb(ctx context.Context, seen domain.PersonSeen) (bool, error)
	SeenOnMac(ctx context.Context, seen domain.PersonSeen) (bool, error)
	List(ctx context.Context) ([]domain.Person, error)
	Delete(ctx context.Context, spotifyUserID string) error
	AdminIDs(ctx context.Context) ([]uuid.UUID, error)
}
