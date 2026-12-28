package repository

import (
	"context"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

type LinkRepository interface {
	Create(ctx context.Context, link domain.NewLink) error
	FindByProof(ctx context.Context, proofHash []byte) (domain.Link, error)
}
