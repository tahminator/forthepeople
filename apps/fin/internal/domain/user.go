package domain

import "github.com/tahminator/forthepeople/internal/users"

type UserOverview struct {
	users.User

	ConnectionsLinked int  `db:"connections_linked"`
	PlaidConfigured   bool `db:"plaid_configured"`
	AlpacaConfigured  bool `db:"alpaca_configured"`
}

type UserUpdate struct {
	Email             string
	IsAdmin           bool
	ConnectionsLinked *int
}
