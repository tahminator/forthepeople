package mcpserver

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
)

func mapError(_ context.Context, _ mcpkit.Failure, err error) error {
	if errors.Is(err, domain.ErrInvalidBudget) {
		return mcpkit.Reject(err, domain.ErrInvalidBudget)
	}

	return err
}

func define[In, Out any](name metrics.MCPTool, title, description string, scope oauth.Scope, enums map[string][]any) mcpkit.ToolDefinition {
	return mcpkit.Define[In, Out](name, title, description, scope, scope == domain.ScopeRead, enums)
}

func defineOpenWorld[In, Out any](name metrics.MCPTool, title, description string, scope oauth.Scope, enums map[string][]any) mcpkit.ToolDefinition {
	definition := define[In, Out](name, title, description, scope, enums)
	openWorld := true
	definition.Tool.Annotations.OpenWorldHint = &openWorld

	return definition
}

func defineWrite[In, Out any](name metrics.MCPTool, title, description string, idempotent bool, enums map[string][]any) mcpkit.ToolDefinition {
	definition := define[In, Out](name, title, description, domain.ScopeWrite, enums)
	openWorld := false
	definition.Tool.Annotations.IdempotentHint = idempotent
	definition.Tool.Annotations.OpenWorldHint = &openWorld

	return definition
}

func strings2any(values ...string) []any {
	result := make([]any, len(values))

	for i, value := range values {
		result[i] = value
	}

	return result
}

func addTool[In, Out any](server *mcp.Server, t *toolset, name metrics.MCPTool, handler func(ctx context.Context, input In) (Out, error)) {
	call := mcpkit.Call[metrics.MCPTool]{Recorder: t.deps.Recorder, Now: t.deps.Now, Grant: t.grant, MapError: mapError}

	mcpkit.AddTool(server, call, name, Definitions()[name], handler)
}
