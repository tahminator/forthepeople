package mail

import (
	"context"
	"errors"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/secret"
)

var (
	ErrReauthRequired = errors.New("mailbox sign-in rejected")
	ErrAdminPolicy    = errors.New("workspace admin policy blocks access")
	ErrUnavailable    = errors.New("mail server unavailable")
)

type Account struct {
	Email        string
	RefreshToken secret.String
	Username     string
	Password     secret.String
	IMAP         domain.ServerSettings
	SMTP         domain.ServerSettings
}

type Identity struct {
	Email string
}

type Provider interface {
	Verify(ctx context.Context, account Account) (Identity, error)
}

type ContactFinder interface {
	Contacts(ctx context.Context, account Account, query string, limit int) ([]domain.Contact, error)
}

type GoogleGrant struct {
	Subject       string
	Email         string
	EmailVerified bool
	HostedDomain  *string
	RefreshToken  secret.String
	Scopes        []string
}

type GoogleAuthorizer interface {
	AuthCodeURL(state, nonce, verifier, loginHint string) string
	Exchange(ctx context.Context, code, verifier, nonce string) (GoogleGrant, error)
	Revoke(ctx context.Context, refreshToken secret.String) error
	RequiredScopes() []string
}
