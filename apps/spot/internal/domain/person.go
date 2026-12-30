package domain

import (
	"time"
	"uuid"
)

const SpotifyPeopleLimit = 5

type Person struct {
	SpotifyUserID string     `db:"spotify_user_id"`
	DisplayName   string     `db:"display_name"`
	Email         *string    `db:"email"`
	WebSeenAt     *time.Time `db:"web_seen_at"`
	MacSeenAt     *time.Time `db:"mac_seen_at"`
	CreatedAt     time.Time  `db:"created_at"`
}

type PersonSeen struct {
	SpotifyUserID string
	DisplayName   string
	UserID        *uuid.UUID
}
