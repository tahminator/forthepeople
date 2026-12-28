package oauth

import (
	"errors"
	"slices"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/users"
)

var (
	ErrInvalidAccessToken = errors.New("invalid access token")
	ErrNoAccount          = errors.New("the token's person has no account in this app yet")
)

type AccessGrant struct {
	User      users.User
	GrantID   uuid.UUID
	ClientID  string
	Resource  string
	Scopes    []Scope
	ExpiresAt time.Time
}

func (g AccessGrant) Has(scope Scope) bool {
	return slices.Contains(g.Scopes, scope)
}
