package server

import (
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/oauthserver"
)

const EmbedResourceMetadataPath = "/.well-known/oauth-protected-resource/api/embeds"

func OAuthResources(publicURL string) []oauthserver.ProtectedResource {
	embed := []oauth.Scope{domain.ScopeEmbed}

	return []oauthserver.ProtectedResource{
		oauthserver.MCPResource(publicURL, domain.MCPScopes(), domain.ScopeRead),
		{URL: EmbedResource(publicURL), MetadataPath: EmbedResourceMetadataPath, Scopes: embed, DefaultScopes: embed, RequiredScope: domain.ScopeEmbed},
	}
}

func EmbedResource(publicURL string) string {
	return publicURL + "/api/embeds"
}
