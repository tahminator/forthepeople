package mcpserver

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const endpointDescription = "Connect any MCP client to this URL with the sklcreds:read scope. Tools are listed in the x-mcp-tools extension; get_credentials returns the person's school email, password and current authenticator code in plain text. No tool can change or delete the saved login."

func ToolDocuments() []mcpkit.ToolDocument {
	return mcpkit.ToolDocuments(metrics.AllMCPTools(), Definitions())
}

func Document(api huma.API) {
	mcpkit.Document(api, endpointDescription, domain.ScopeRead, ToolDocuments())
}
