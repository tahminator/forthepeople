package mcpserver

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
)

func mapError(_ context.Context, failure mcpkit.Failure, err error) error {
	switch {
	case errors.Is(err, errs.ErrInvalid):
		return mcpkit.Reject(err, errs.ErrInvalid)
	case errors.Is(err, errs.ErrReauthRequired):
		return mcpkit.Public("this mailbox needs to be reconnected in eml")
	case errors.Is(err, errs.ErrUnavailable):
		return mcpkit.Unavailable("mail provider is temporarily unavailable; try again later", err)
	case errors.Is(err, context.DeadlineExceeded) && failure.Scope == domain.ScopeSend:
		return mcpkit.Public("sending took too long and may not have finished; check Sent in eml before trying again")
	}

	return err
}

func define[In, Out any](name metrics.MCPTool, title, description string, scope oauth.Scope, enums map[string][]any) mcpkit.ToolDefinition {
	return mcpkit.Define[In, Out](name, title, description, scope, scope == domain.ScopeRead, enums)
}

func defineDraft[In, Out any](name metrics.MCPTool, title, description string, idempotent bool, enums map[string][]any) mcpkit.ToolDefinition {
	definition := define[In, Out](name, title, description, domain.ScopeDraft, enums)
	openWorld := false
	definition.Tool.Annotations.IdempotentHint = idempotent
	definition.Tool.Annotations.OpenWorldHint = &openWorld

	return definition
}

func defineSend[In, Out any](name metrics.MCPTool, title, description string, enums map[string][]any) mcpkit.ToolDefinition {
	definition := define[In, Out](name, title, description, domain.ScopeSend, enums)
	definition.Tool.Annotations.IdempotentHint = false

	return definition
}

func addTool[In, Out any](server *mcp.Server, t *toolset, name metrics.MCPTool, handler func(ctx context.Context, input In) (Out, error)) {
	call := mcpkit.Call[metrics.MCPTool]{Recorder: t.deps.Recorder, Now: t.deps.Now, Grant: t.grant, MapError: mapError}

	mcpkit.AddTool(server, call, name, Definitions()[name], handler)
}
