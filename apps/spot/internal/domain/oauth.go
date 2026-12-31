package domain

import "github.com/tahminator/forthepeople/internal/oauth"

const (
	ScopeRead    oauth.Scope = "spot:read"
	ScopeControl oauth.Scope = "spot:control"
)

func Scopes() oauth.Scopes {
	return oauth.Scopes{ScopeRead, ScopeControl}
}

func MCPScopes() []oauth.Scope {
	return []oauth.Scope{ScopeRead, ScopeControl}
}
