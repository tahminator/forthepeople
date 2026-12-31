package mcpserver

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
)

type PlaybackReader interface {
	Playback(ctx context.Context, userID uuid.UUID) (*domain.Playback, error)
}

type Player interface {
	Search(ctx context.Context, userID uuid.UUID, text string, kinds []domain.MusicKind) ([]domain.MusicItem, error)
	Devices(ctx context.Context, userID uuid.UUID) ([]domain.Device, error)
	Control(ctx context.Context, userID uuid.UUID, command domain.PlayerCommand) error
}
