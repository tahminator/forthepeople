package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
)

type ToolDefinition struct {
	Tool  *mcp.Tool
	Scope domain.Scope
}

var errInvalidParams = errors.New("invalid params")

func invalidParams(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errInvalidParams, fmt.Sprintf(format, args...))
}

func define[In, Out any](name metrics.MCPTool, title, description string, scope domain.Scope, enums map[string][]any) ToolDefinition {
	input, err := jsonschema.For[In](nil)
	if err != nil {
		panic(fmt.Sprintf("input schema for %s: %v", name, err))
	}

	output, err := jsonschema.For[Out](nil)
	if err != nil {
		panic(fmt.Sprintf("output schema for %s: %v", name, err))
	}

	for field, values := range enums {
		setEnum(input, field, values)
	}

	readOnly := scope == domain.ScopeRead
	idempotent := true
	destructive := false
	openWorld := !readOnly

	return ToolDefinition{
		Tool: &mcp.Tool{
			Name:         name.String(),
			Title:        title,
			Description:  description,
			InputSchema:  input,
			OutputSchema: output,
			Annotations: &mcp.ToolAnnotations{
				Title:           title,
				ReadOnlyHint:    readOnly,
				DestructiveHint: &destructive,
				IdempotentHint:  idempotent,
				OpenWorldHint:   &openWorld,
			},
		},
		Scope: scope,
	}
}

func defineDraft[In, Out any](name metrics.MCPTool, title, description string, idempotent bool, enums map[string][]any) ToolDefinition {
	definition := define[In, Out](name, title, description, domain.ScopeDraft, enums)
	openWorld := false
	definition.Tool.Annotations.IdempotentHint = idempotent
	definition.Tool.Annotations.OpenWorldHint = &openWorld

	return definition
}

func defineSend[In, Out any](name metrics.MCPTool, title, description string, enums map[string][]any) ToolDefinition {
	definition := define[In, Out](name, title, description, domain.ScopeWrite, enums)
	definition.Tool.Annotations.IdempotentHint = false

	return definition
}

func setEnum(schema *jsonschema.Schema, field string, values []any) {
	property, ok := schema.Properties[field]
	if !ok {
		panic(fmt.Sprintf("enum for unknown field %q", field))
	}

	if property.Items != nil {
		property.Items.Enum = values

		return
	}

	property.Enum = values
}

func addTool[In, Out any](server *mcp.Server, t *toolset, name metrics.MCPTool, handler func(ctx context.Context, input In) (Out, error)) {
	definition := Definitions()[name]

	mcp.AddTool(server, definition.Tool, func(ctx context.Context, _ *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
		started := t.deps.Now()

		output, err := handler(ctx, input)

		t.deps.Recorder.MCPToolCalled(name, toolOutcomeOf(err), t.deps.Now().Sub(started))

		if err != nil {
			var zero Out

			return nil, zero, publicError(ctx, name, t.grant, err)
		}

		return nil, output, nil
	})
}

func toolOutcomeOf(err error) metrics.ToolOutcome {
	switch {
	case err == nil:
		return metrics.ToolOutcomeSuccess
	case errors.Is(err, errInvalidParams):
		return metrics.ToolOutcomeInvalidParams
	case errors.Is(err, domain.ErrNotFound):
		return metrics.ToolOutcomeNotFound
	case rejected(err) != nil:
		return metrics.ToolOutcomeInvalidParams
	}

	return metrics.ToolOutcomeError
}

func publicError(ctx context.Context, name metrics.MCPTool, grant domain.AccessGrant, err error) error {
	switch {
	case errors.Is(err, errInvalidParams):
		return errors.New(strings.TrimPrefix(err.Error(), errInvalidParams.Error()+": "))
	case errors.Is(err, domain.ErrNotFound):
		return errors.New("not found")
	case rejected(err) != nil:
		return errors.New(strings.TrimPrefix(err.Error(), rejected(err).Error()+": "))
	case errors.Is(err, domain.ErrReauthRequired):
		return errors.New("this account needs to be reconnected in cal")
	case errors.Is(err, domain.ErrThrottled):
		return errors.New(err.Error())
	case errors.Is(err, domain.ErrUnavailable):
		slog.WarnContext(ctx, "mcp upstream unavailable", "tool", name.String(), "user_id", grant.User.ID, "grant_id", grant.GrantID, "err", err)

		return errors.New("calendar provider is temporarily unavailable; try again later")
	case errors.Is(err, context.DeadlineExceeded) && writes(name):
		return errors.New("writing the event took too long and may not have finished; check your calendar in cal before trying again")
	case errors.Is(err, context.DeadlineExceeded):
		return errors.New("the query took too long; narrow the date range or filters")
	}

	slog.ErrorContext(ctx, "mcp tool failed", "tool", name.String(), "user_id", grant.User.ID, "grant_id", grant.GrantID, "err", err)

	return errors.New("internal error")
}

func writes(name metrics.MCPTool) bool {
	return Definitions()[name].Scope == domain.ScopeWrite
}

func rejected(err error) error {
	for _, sentinel := range []error{domain.ErrNotAllowed, domain.ErrConflict, domain.ErrInvalid} {
		if errors.Is(err, sentinel) {
			return sentinel
		}
	}

	return nil
}
