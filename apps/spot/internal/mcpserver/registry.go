package mcpserver

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const notConnectedMessage = "Spotify is not connected to spot yet; ask the person to connect it in the app first"

func mapError(_ context.Context, _ mcpkit.Failure, err error) error {
	if errors.Is(err, domain.ErrNotConnected) {
		return mcpkit.Public(notConnectedMessage)
	}

	return err
}

func addTool[In, Out any](server *mcp.Server, t *toolset, name metrics.MCPTool, handler func(ctx context.Context, input In) (Out, error)) {
	call := mcpkit.Call[metrics.MCPTool]{Recorder: t.deps.Recorder, Now: t.deps.Now, Grant: t.grant, MapError: mapError}

	mcpkit.AddTool(server, call, name, Definitions()[name], handler)
}
