package domain

import (
	"slices"
	"uuid"

	"github.com/tahminator/forthepeople/internal/users"
)

type Access struct {
	App     string `db:"app"`
	IsAdmin bool   `db:"is_admin"`
}

type Member struct {
	users.User
	Access []Access
}

func (m Member) AccessTo(app string) (Access, bool) {
	index := slices.IndexFunc(m.Access, func(access Access) bool { return access.App == app })
	if index < 0 {
		return Access{}, false
	}

	return m.Access[index], true
}

func (m Member) AdminOf(app string) bool {
	access, ok := m.AccessTo(app)

	return ok && (access.IsAdmin || m.IsAdmin)
}

func (m Member) Manages(app string) bool {
	if m.IsAdmin {
		return true
	}

	access, ok := m.AccessTo(app)

	return ok && access.IsAdmin
}

type MemberInput struct {
	Email   string
	IsAdmin bool
	Access  []Access
}

type AccountChange struct {
	Email   string
	IsAdmin bool
}

type AccessChange struct {
	UserID  uuid.UUID
	Account *AccountChange
	Removed []string
	Granted []Access
	Events  []Event
}
