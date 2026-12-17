package domain

import "github.com/tahminator/forthepeople/internal/oauth"

const (
	ScopeRead  oauth.Scope = "cal:read"
	ScopeDraft oauth.Scope = "cal:draft"
	ScopeWrite oauth.Scope = "cal:write"
	ScopeEmbed oauth.Scope = "cal:embed"
)

func Scopes() oauth.Scopes {
	return oauth.Scopes{ScopeRead, ScopeDraft, ScopeWrite, ScopeEmbed}
}

func MCPScopes() []oauth.Scope {
	return []oauth.Scope{ScopeRead, ScopeDraft, ScopeWrite}
}
