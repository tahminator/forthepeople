package session

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tahminator/forthepeople/internal/accesstoken"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/users"
)

type AccessTokenVerifier interface {
	VerifyAccessToken(ctx context.Context, raw, audience string) (accesstoken.Claims, error)
}

type accountFinder interface {
	FindByEmail(ctx context.Context, email string) (users.User, error)
}

type ResourceVerifier struct {
	tokens   AccessTokenVerifier
	accounts accountFinder
	resource string
	scopes   oauth.Scopes
}

func NewResourceVerifier(tokens AccessTokenVerifier, accounts accountFinder, resource string, scopes oauth.Scopes) *ResourceVerifier {
	return &ResourceVerifier{tokens: tokens, accounts: accounts, resource: resource, scopes: scopes}
}

func (v *ResourceVerifier) VerifyAccessToken(ctx context.Context, raw string) (oauth.AccessGrant, error) {
	claims, err := v.tokens.VerifyAccessToken(ctx, raw, v.resource)
	if errors.Is(err, accesstoken.ErrInvalid) {
		return oauth.AccessGrant{}, oauth.ErrInvalidAccessToken
	}

	if err != nil {
		return oauth.AccessGrant{}, fmt.Errorf("verify access token: %w", err)
	}

	user, err := v.accounts.FindByEmail(ctx, claims.Email)
	if errors.Is(err, errs.ErrNotFound) {
		return oauth.AccessGrant{}, oauth.ErrNoAccount
	}

	if err != nil {
		return oauth.AccessGrant{}, fmt.Errorf("find account: %w", err)
	}

	return oauth.AccessGrant{
		User:      user,
		GrantID:   claims.GrantID,
		ClientID:  claims.ClientID,
		Resource:  claims.Audience,
		Scopes:    v.known(claims.Scope),
		ExpiresAt: claims.Expiry(),
	}, nil
}

func (v *ResourceVerifier) known(scope string) []oauth.Scope {
	var known []oauth.Scope

	for field := range strings.FieldsSeq(scope) {
		if parsed, err := v.scopes.Parse(field); err == nil {
			known = append(known, parsed...)
		}
	}

	return known
}
