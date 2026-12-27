package mcpserver

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
)

type CredentialReader interface {
	Login(ctx context.Context, userID uuid.UUID) (domain.Login, error)
}
