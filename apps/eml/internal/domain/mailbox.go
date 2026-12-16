package domain

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/secret"
)

const MailboxLimit = 10

type MailboxKind string

const (
	MailboxKindGoogle MailboxKind = "google"
	MailboxKindIMAP   MailboxKind = "imap"
)

func (k MailboxKind) Valid() bool {
	switch k {
	case MailboxKindGoogle, MailboxKindIMAP:
		return true
	}

	return false
}

type MailboxStatus string

const (
	MailboxStatusActive      MailboxStatus = "active"
	MailboxStatusNeedsReauth MailboxStatus = "needs_reauth"
	MailboxStatusError       MailboxStatus = "error"
)

func (s MailboxStatus) Valid() bool {
	switch s {
	case MailboxStatusActive, MailboxStatusNeedsReauth, MailboxStatusError:
		return true
	}

	return false
}

type ConnectionSecurity string

const (
	ConnectionSecurityTLS      ConnectionSecurity = "tls"
	ConnectionSecurityStartTLS ConnectionSecurity = "starttls"
)

func (s ConnectionSecurity) Valid() bool {
	switch s {
	case ConnectionSecurityTLS, ConnectionSecurityStartTLS:
		return true
	}

	return false
}

type MailboxColor string

const (
	MailboxColorBlue   MailboxColor = "blue"
	MailboxColorGray   MailboxColor = "gray"
	MailboxColorIndigo MailboxColor = "indigo"
	MailboxColorTeal   MailboxColor = "teal"
	MailboxColorPink   MailboxColor = "pink"
)

func MailboxColors() []MailboxColor {
	return []MailboxColor{MailboxColorBlue, MailboxColorGray, MailboxColorIndigo, MailboxColorTeal, MailboxColorPink}
}

func (c MailboxColor) Valid() bool {
	switch c {
	case MailboxColorBlue, MailboxColorGray, MailboxColorIndigo, MailboxColorTeal, MailboxColorPink:
		return true
	}

	return false
}

type Mailbox struct {
	ID                     uuid.UUID           `db:"id"`
	UserID                 uuid.UUID           `db:"user_id"`
	Kind                   MailboxKind         `db:"kind"`
	Email                  string              `db:"email"`
	DisplayName            *string             `db:"display_name"`
	SenderName             *string             `db:"sender_name"`
	Color                  MailboxColor        `db:"color"`
	Position               int                 `db:"position"`
	Status                 MailboxStatus       `db:"status"`
	GoogleSub              *string             `db:"google_sub"`
	GoogleHostedDomain     *string             `db:"google_hosted_domain"`
	RefreshTokenCiphertext *string             `db:"refresh_token_ciphertext"`
	IMAPHost               *string             `db:"imap_host"`
	IMAPPort               *int                `db:"imap_port"`
	IMAPSecurity           *ConnectionSecurity `db:"imap_security"`
	SMTPHost               *string             `db:"smtp_host"`
	SMTPPort               *int                `db:"smtp_port"`
	SMTPSecurity           *ConnectionSecurity `db:"smtp_security"`
	Username               *string             `db:"username"`
	PasswordCiphertext     *string             `db:"password_ciphertext"`
	LastSyncedAt           *time.Time          `db:"last_synced_at"`
	LastError              *string             `db:"last_error"`
	CreatedAt              time.Time           `db:"created_at"`
	IsDefault              bool                `db:"is_default"`
}

type SyncResult struct {
	Status    MailboxStatus
	LastError *string
	SyncedAt  *time.Time
}

type ServerSettings struct {
	Host     string
	Port     int
	Security ConnectionSecurity
}

type IMAPSettings struct {
	Email    string
	Username string
	Password secret.String
	IMAP     ServerSettings
	SMTP     ServerSettings
}

type MailboxCredentials struct {
	GoogleSub              *string
	GoogleHostedDomain     *string
	RefreshTokenCiphertext *string
	IMAPHost               *string
	IMAPPort               *int
	IMAPSecurity           *ConnectionSecurity
	SMTPHost               *string
	SMTPPort               *int
	SMTPSecurity           *ConnectionSecurity
	Username               *string
	PasswordCiphertext     *string
}

type NewMailbox struct {
	ID          uuid.UUID
	Kind        MailboxKind
	Email       string
	DisplayName *string
	Color       MailboxColor
	Credentials MailboxCredentials
}

type MailboxUpdate struct {
	DisplayName *string
	SenderName  *string
	Color       *MailboxColor
	Position    *int
}

type DiscoverySource string

const (
	DiscoverySourceMX         DiscoverySource = "mx"
	DiscoverySourceAutoconfig DiscoverySource = "autoconfig"
	DiscoverySourceISPDB      DiscoverySource = "ispdb"
	DiscoverySourceSRV        DiscoverySource = "srv"
	DiscoverySourceGuess      DiscoverySource = "guess"
)

type MailboxDiscovery struct {
	Google       bool
	ProviderName *string
	Username     string
	IMAP         ServerSettings
	SMTP         ServerSettings
	Source       DiscoverySource
}
