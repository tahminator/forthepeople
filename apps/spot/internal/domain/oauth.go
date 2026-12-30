package domain

import "github.com/tahminator/forthepeople/internal/oauth"

const ScopeRead oauth.Scope = "spot:read"

func Scopes() oauth.Scopes {
	return oauth.Scopes{ScopeRead}
}

func MCPScopes() []oauth.Scope {
	return []oauth.Scope{ScopeRead}
}
