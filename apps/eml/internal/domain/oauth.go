package domain

import "github.com/tahminator/forthepeople/internal/oauth"

const (
	ScopeRead  oauth.Scope = "eml:read"
	ScopeDraft oauth.Scope = "eml:draft"
	ScopeSend  oauth.Scope = "eml:send"
)

func Scopes() oauth.Scopes {
	return oauth.Scopes{ScopeRead, ScopeDraft, ScopeSend}
}

func MCPScopes() []oauth.Scope {
	return Scopes()
}
