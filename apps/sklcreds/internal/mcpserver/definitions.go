package mcpserver

import (
	"sync"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

var Definitions = sync.OnceValue(func() map[metrics.MCPTool]mcpkit.ToolDefinition {
	return map[metrics.MCPTool]mcpkit.ToolDefinition{
		metrics.ToolGetCredentials: mcpkit.Define[EmptyInput, GetCredentialsOutput](
			metrics.ToolGetCredentials,
			"Get school login",
			"Returns the person's saved school email and password, and the current authenticator (TOTP) code with the milliseconds until it expires. Use them only to sign in to the person's school sites when they ask; never share the password anywhere else. If remainingMs is short, wait and call again for a fresh code.",
			domain.ScopeRead,
			true,
			nil,
		),
	}
})
