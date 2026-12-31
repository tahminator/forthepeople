package mcpserver

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const notConnectedMessage = "Spotify is not connected to spot yet; ask the person to connect it in the app first"

func mapError(_ context.Context, _ mcpkit.Failure, err error) error {
	switch {
	case errors.Is(err, domain.ErrNotConnected):
		return mcpkit.Public(notConnectedMessage)
	case errors.Is(err, errs.ErrInvalid):
		return mcpkit.Reject(err, errs.ErrInvalid)
	case errors.Is(err, errs.ErrReauthRequired):
		return mcpkit.Public("Spotify no longer accepts this connection; ask the person to reconnect Spotify in spot")
	case errors.Is(err, context.DeadlineExceeded):
		return mcpkit.Unavailable("Spotify took too long to answer; check get_now_playing before trying again", err)
	case errors.Is(err, errs.ErrUnavailable):
		return mcpkit.Unavailable("Spotify is temporarily unavailable; try again later", err)
	}

	return err
}

func addTool[In, Out any](server *mcp.Server, t *toolset, name metrics.MCPTool, handler func(ctx context.Context, input In) (Out, error)) {
	call := mcpkit.Call[metrics.MCPTool]{Recorder: t.deps.Recorder, Now: t.deps.Now, Grant: t.grant, MapError: mapError}

	mcpkit.AddTool(server, call, name, Definitions()[name], handler)
}
