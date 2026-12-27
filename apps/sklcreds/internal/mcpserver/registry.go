package mcpserver

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const noCredentialsMessage = "no school login is saved in sklcreds yet; ask the person to save one in the app first"

func mapError(_ context.Context, _ mcpkit.Failure, err error) error {
	if errors.Is(err, domain.ErrNoCredentials) {
		return mcpkit.Public(noCredentialsMessage)
	}

	return err
}

func addTool[In, Out any](server *mcp.Server, t *toolset, name metrics.MCPTool, handler func(ctx context.Context, input In) (Out, error)) {
	call := mcpkit.Call[metrics.MCPTool]{Recorder: t.deps.Recorder, Now: t.deps.Now, Grant: t.grant, MapError: mapError}

	mcpkit.AddTool(server, call, name, Definitions()[name], handler)
}
