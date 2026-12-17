package mcpserver

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const endpointDescription = "Connect any MCP client to this URL. Tools are listed in the x-mcp-tools extension; refresh_data needs the fin:sync scope, and set_transaction_category, create_budget, update_budget and set_subscription need the fin:write scope; each is hidden from tools/list without its scope. No tool can link, reconnect or remove a bank."

func ToolDocuments() []mcpkit.ToolDocument {
	return mcpkit.ToolDocuments(metrics.AllMCPTools(), Definitions())
}

func Document(api huma.API) {
	mcpkit.Document(api, endpointDescription, domain.ScopeRead, ToolDocuments())
}
