package mcpserver

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
)

type PlaybackReader interface {
	Playback(ctx context.Context, userID uuid.UUID) (*domain.Playback, error)
}
