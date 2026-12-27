package domain

import (
	"time"
	"uuid"
)

type Authorization struct {
	ID            uuid.UUID  `db:"id"`
	App           string     `db:"app"`
	UserID        *uuid.UUID `db:"user_id"`
	SessionID     *uuid.UUID `db:"session_id"`
	State         string     `db:"state"`
	Nonce         string     `db:"nonce"`
	CodeChallenge string     `db:"code_challenge"`
	ExpiresAt     time.Time  `db:"expires_at"`
}

type NewAuthorization struct {
	App           string
	RequestHash   []byte
	CodeHash      []byte
	UserID        *uuid.UUID
	SessionID     *uuid.UUID
	State         string
	Nonce         string
	CodeChallenge string
	ExpiresAt     time.Time
}

type SignIn struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
}

type Claims struct {
	UserID    uuid.UUID
	GoogleSub string
	Email     string
	Name      *string
	IsAdmin   bool
	SessionID uuid.UUID
	Nonce     string
}

type Link struct {
	App       string    `db:"app"`
	SessionID uuid.UUID `db:"session_id"`
	UserID    uuid.UUID `db:"user_id"`
}

type NewLink struct {
	Link
	ProofHash []byte
}
