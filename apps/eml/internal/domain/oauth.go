package domain

import (
	"github.com/tahminator/forthepeople/internal/catalog"
	"github.com/tahminator/forthepeople/internal/oauth"
)

const (
	ScopeRead     = catalog.EmlRead
	ScopeDraft    = catalog.EmlDraft
	ScopeSend     = catalog.EmlSend
	ScopeOrganize = catalog.EmlOrganize
)

func Scopes() oauth.Scopes {
	return catalog.MustFind(App).Scopes()
}

func MCPScopes() []oauth.Scope {
	resource, _ := catalog.MustFind(App).Resource(catalog.MCPPath)

	return resource.Scopes
}
