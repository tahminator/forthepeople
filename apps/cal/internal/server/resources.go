package server

import (
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/catalog"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
)

const EmbedResourceMetadataPath = mcpkit.ResourceMetadataPrefix + catalog.CalEmbedsPath

func Resources(publicURL, authorizationServer string) []mcpkit.Resource {
	return []mcpkit.Resource{
		mcpkit.MCPResource(publicURL, authorizationServer, domain.App, domain.MCPScopes()),
		{URL: EmbedResource(publicURL), MetadataPath: EmbedResourceMetadataPath, AuthorizationServer: authorizationServer, Scopes: []oauth.Scope{domain.ScopeEmbed}, Name: domain.App},
	}
}

func EmbedResource(publicURL string) string {
	return publicURL + catalog.CalEmbedsPath
}
