package mcpserver

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const endpointDescription = "Connect any MCP client to this URL with the spot:read scope. Tools are listed in the x-mcp-tools extension; get_now_playing returns the song on the person's Spotify player. No tool can change playback or the library."

func ToolDocuments() []mcpkit.ToolDocument {
	return mcpkit.ToolDocuments(metrics.AllMCPTools(), Definitions())
}

func Document(api huma.API) {
	mcpkit.Document(api, endpointDescription, domain.ScopeRead, ToolDocuments())
}
