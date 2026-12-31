package mcpserver

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const endpointDescription = "Connect any MCP client to this URL with the spot:read scope, and spot:control to change what plays. Tools are listed in the x-mcp-tools extension with the scope each one needs. No tool can read or change the library."

func ToolDocuments() []mcpkit.ToolDocument {
	return mcpkit.ToolDocuments(metrics.AllMCPTools(), Definitions())
}

func Document(api huma.API) {
	mcpkit.Document(api, endpointDescription, domain.ScopeRead, ToolDocuments())
}
