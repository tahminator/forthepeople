package domain

import (
	"time"
	"uuid"
)

type CalConnection struct {
	UserID                 uuid.UUID  `db:"user_id"`
	ClientID               string     `db:"client_id"`
	RefreshTokenCiphertext string     `db:"refresh_token_ciphertext"`
	AccessTokenCiphertext  *string    `db:"access_token_ciphertext"`
	AccessTokenExpiresAt   *time.Time `db:"access_token_expires_at"`
	Scope                  string     `db:"scope"`
	CreatedAt              time.Time  `db:"created_at"`
	UpdatedAt              time.Time  `db:"updated_at"`
}

type NewCalConnection struct {
	ClientID string
	Tokens   CalTokens
}

type CalTokens struct {
	RefreshTokenCiphertext string
	AccessTokenCiphertext  *string
	AccessTokenExpiresAt   *time.Time
	Scope                  string
}

type CalStatus struct {
	Available   bool
	URL         string
	ConnectedAt *time.Time
}

type CalEmbed struct {
	URL       string
	ExpiresAt time.Time
}
