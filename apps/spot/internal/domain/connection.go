package domain

import (
	"fmt"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

var ErrNotConnected = fmt.Errorf("%w: Spotify isn't connected to spot yet", errs.ErrNotFound)

type Connection struct {
	UserID                 uuid.UUID `db:"user_id"`
	SpotifyUserID          string    `db:"spotify_user_id"`
	DisplayName            string    `db:"display_name"`
	RefreshTokenCiphertext string    `db:"refresh_token_ciphertext"`
	CreatedAt              time.Time `db:"created_at"`
	UpdatedAt              time.Time `db:"updated_at"`
}

type AccessToken struct {
	Value     secret.String
	ExpiresAt time.Time
}

type Playback struct {
	Playing       bool
	Track         string
	Artists       []string
	Album         string
	URI           string
	URL           string
	Progress      time.Duration
	Duration      time.Duration
	Device        string
	VolumePercent *int
	Shuffle       bool
	Repeat        RepeatMode
}
