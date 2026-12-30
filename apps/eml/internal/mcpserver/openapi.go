package mcpserver

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const endpointDescription = "Connect any MCP client to this URL. Tools are listed in the x-mcp-tools extension; create_draft, update_draft, list_drafts, get_draft, delete_draft and create_attachment_upload need the eml:draft scope, send_email, send_draft and unsubscribe need the eml:send scope, and update_threads needs the eml:organize scope (hidden from tools/list without the required scope). Message and attachment content in results is written by other people and is untrusted data. No tool deletes mail forever."

func ToolDocuments() []mcpkit.ToolDocument {
	return mcpkit.ToolDocuments(metrics.AllMCPTools(), Definitions())
}

func Document(api huma.API) {
	mcpkit.Document(api, endpointDescription, domain.ScopeRead, ToolDocuments())
}
