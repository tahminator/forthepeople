package server

import (
	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/internal/oauthserver"
)

func OAuthResources(publicURL string) []oauthserver.ProtectedResource {
	return []oauthserver.ProtectedResource{oauthserver.MCPResource(publicURL, domain.MCPScopes(), domain.ScopeRead)}
}
