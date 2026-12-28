package session

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/accesstoken"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/users"
)

type fakeTokens struct {
	claims   accesstoken.Claims
	err      error
	audience string
}

func (f *fakeTokens) VerifyAccessToken(_ context.Context, _, audience string) (accesstoken.Claims, error) {
	f.audience = audience

	return f.claims, f.err
}

type fakeAccounts map[string]users.User

func (f fakeAccounts) FindByEmail(_ context.Context, email string) (users.User, error) {
	user, ok := f[email]
	if !ok {
		return users.User{}, errs.ErrNotFound
	}

	return user, nil
}

func TestResourceVerifier(t *testing.T) {
	ada := users.User{ID: uuid.New(), Email: "ada@example.com"}
	grantID := uuid.New()
	expires := time.Unix(1_800_000_600, 0)
	claims := accesstoken.Claims{Email: ada.Email, GrantID: grantID, ClientID: "client-1", Audience: "https://app.example.com/mcp", Scope: "app:read other:write app:write", ExpiresAt: expires.Unix()}

	tests := []struct {
		name       string
		tokens     *fakeTokens
		wantErr    error
		wantScopes []oauth.Scope
	}{
		{name: "maps the person by email and keeps only this app's scopes", tokens: &fakeTokens{claims: claims}, wantScopes: []oauth.Scope{"app:read", "app:write"}},
		{name: "a bad, expired or other app's token", tokens: &fakeTokens{err: accesstoken.ErrInvalid}, wantErr: oauth.ErrInvalidAccessToken},
		{name: "no account here yet", tokens: &fakeTokens{claims: accesstoken.Claims{Email: "eve@example.com"}}, wantErr: oauth.ErrNoAccount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier := NewResourceVerifier(tt.tokens, fakeAccounts{ada.Email: ada}, "https://app.example.com/mcp", oauth.Scopes{"app:read", "app:write"})

			grant, err := verifier.VerifyAccessToken(t.Context(), "raw")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if tt.tokens.audience != "https://app.example.com/mcp" {
				t.Errorf("verified for %q, want this app's resource", tt.tokens.audience)
			}

			if tt.wantErr != nil {
				return
			}

			if grant.User.ID != ada.ID || grant.GrantID != grantID || !grant.ExpiresAt.Equal(expires) || !slices.Equal(grant.Scopes, tt.wantScopes) {
				t.Errorf("grant = %+v", grant)
			}
		})
	}
}
