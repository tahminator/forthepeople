package domain

import (
	"time"
	"uuid"
)

const AccountLimit = 10

type AccountStatus string

const (
	AccountStatusActive      AccountStatus = "active"
	AccountStatusNeedsReauth AccountStatus = "needs_reauth"
	AccountStatusError       AccountStatus = "error"
)

func (s AccountStatus) Valid() bool {
	switch s {
	case AccountStatusActive, AccountStatusNeedsReauth, AccountStatusError:
		return true
	}

	return false
}

type AccountColor string

const (
	AccountColorBlue   AccountColor = "blue"
	AccountColorGray   AccountColor = "gray"
	AccountColorIndigo AccountColor = "indigo"
	AccountColorTeal   AccountColor = "teal"
	AccountColorPink   AccountColor = "pink"
)

func AccountColors() []AccountColor {
	return []AccountColor{AccountColorBlue, AccountColorGray, AccountColorIndigo, AccountColorTeal, AccountColorPink}
}

func (c AccountColor) Valid() bool {
	switch c {
	case AccountColorBlue, AccountColorGray, AccountColorIndigo, AccountColorTeal, AccountColorPink:
		return true
	}

	return false
}

type Account struct {
	ID                     uuid.UUID     `db:"id"`
	UserID                 uuid.UUID     `db:"user_id"`
	Email                  string        `db:"email"`
	DisplayName            *string       `db:"display_name"`
	Color                  AccountColor  `db:"color"`
	Position               int           `db:"position"`
	Status                 AccountStatus `db:"status"`
	GoogleSub              string        `db:"google_sub"`
	GoogleHostedDomain     *string       `db:"google_hosted_domain"`
	RefreshTokenCiphertext *string       `db:"refresh_token_ciphertext"`
	Notify                 bool          `db:"notify"`
	NotifiedThrough        *time.Time    `db:"notified_through"`
	LastSyncedAt           *time.Time    `db:"last_synced_at"`
	LastError              *string       `db:"last_error"`
	CreatedAt              time.Time     `db:"created_at"`
	IsDefault              bool          `db:"is_default"`
}

type AccountCredentials struct {
	GoogleSub              string
	GoogleHostedDomain     *string
	RefreshTokenCiphertext string
}

type NewAccount struct {
	ID          uuid.UUID
	Email       string
	DisplayName *string
	Color       AccountColor
	Credentials AccountCredentials
}

type AccountUpdate struct {
	DisplayName *string
	Color       *AccountColor
	Position    *int
	Notify      *bool
}

type AccountSyncResult struct {
	Status    AccountStatus
	LastError *string
	SyncedAt  *time.Time
}
