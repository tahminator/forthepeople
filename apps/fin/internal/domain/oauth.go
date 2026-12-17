package domain

import "github.com/tahminator/forthepeople/internal/oauth"

const (
	ScopeRead  oauth.Scope = "fin:read"
	ScopeSync  oauth.Scope = "fin:sync"
	ScopeWrite oauth.Scope = "fin:write"
)

func Scopes() oauth.Scopes {
	return oauth.Scopes{ScopeRead, ScopeSync, ScopeWrite}
}

func MCPScopes() []oauth.Scope {
	return Scopes()
}
