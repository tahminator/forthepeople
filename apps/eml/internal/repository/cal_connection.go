package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type CalConnectionRepository interface {
	Find(ctx context.Context, userID uuid.UUID) (domain.CalConnection, error)
	Save(ctx context.Context, userID uuid.UUID, connection domain.NewCalConnection) (domain.CalConnection, error)
	UpdateTokens(ctx context.Context, userID uuid.UUID, tokens domain.CalTokens) error
	Delete(ctx context.Context, userID uuid.UUID) error
}
