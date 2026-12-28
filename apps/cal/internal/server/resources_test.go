package server_test

import (
	"slices"
	"testing"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/server"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
)

func TestEmbedScopeAndResourceSeparation(t *testing.T) {
	resources := server.Resources("https://cal.example.com", "https://auth.example.com")

	if len(resources) != 2 {
		t.Fatalf("got %d resources, want mcp and embeds", len(resources))
	}

	mcp, embed := resources[0], resources[1]

	if mcp.URL != "https://cal.example.com/mcp" || mcp.MetadataPath != mcpkit.MCPResourceMetadataPath || mcp.AuthorizationServer != "https://auth.example.com" {
		t.Errorf("mcp resource = %+v", mcp)
	}

	if slices.Contains(mcp.Scopes, domain.ScopeEmbed) {
		t.Errorf("mcp resource allows %s", domain.ScopeEmbed)
	}

	if embed.URL != server.EmbedResource("https://cal.example.com") || embed.MetadataPath != server.EmbedResourceMetadataPath || embed.AuthorizationServer != "https://auth.example.com" {
		t.Errorf("embed resource = %+v", embed)
	}

	if !slices.Equal(embed.Scopes, []oauth.Scope{domain.ScopeEmbed}) {
		t.Errorf("embed resource scopes = %v, want only %s", embed.Scopes, domain.ScopeEmbed)
	}
}
