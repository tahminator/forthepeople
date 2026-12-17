package server_test

import (
	"slices"
	"testing"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/server"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/oauthserver"
)

func TestEmbedScopeAndResourceSeparation(t *testing.T) {
	resources := server.OAuthResources("https://cal.example.com")

	if len(resources) != 2 {
		t.Fatalf("got %d resources, want mcp and embeds", len(resources))
	}

	mcp, embed := resources[0], resources[1]

	if mcp.URL != "https://cal.example.com/mcp" || mcp.MetadataPath != oauthserver.MCPResourceMetadataPath || mcp.RequiredScope != domain.ScopeRead {
		t.Errorf("mcp resource = %+v", mcp)
	}

	if slices.Contains(mcp.Scopes, domain.ScopeEmbed) {
		t.Errorf("mcp resource allows %s", domain.ScopeEmbed)
	}

	only := []oauth.Scope{domain.ScopeEmbed}

	if embed.URL != server.EmbedResource("https://cal.example.com") || embed.MetadataPath != server.EmbedResourceMetadataPath {
		t.Errorf("embed resource = %+v", embed)
	}

	if !slices.Equal(embed.Scopes, only) || !slices.Equal(embed.DefaultScopes, only) || embed.RequiredScope != domain.ScopeEmbed {
		t.Errorf("embed resource scopes = %+v, want only %s", embed, domain.ScopeEmbed)
	}
}
