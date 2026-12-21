package mcpkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

type ToolDefinition struct {
	Tool  *mcp.Tool
	Scope oauth.Scope
}

var ErrInvalidParams = errors.New("invalid params")

func InvalidParams(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidParams, fmt.Sprintf(format, args...))
}

func Define[In, Out any](name fmt.Stringer, title, description string, scope oauth.Scope, readOnly bool, enums map[string][]any) ToolDefinition {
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

type ToolRecorder[N fmt.Stringer] interface {
	MCPToolCalled(tool N, outcome telemetry.ToolOutcome, elapsed time.Duration)
}

type Failure struct {
	Tool  string
	Scope oauth.Scope
	Grant oauth.AccessGrant
}

type Call[N fmt.Stringer] struct {
	Recorder ToolRecorder[N]
	Now      func() time.Time
	Grant    oauth.AccessGrant
	MapError func(ctx context.Context, failure Failure, err error) error
}

func AddTool[N fmt.Stringer, In, Out any](server *mcp.Server, call Call[N], name N, definition ToolDefinition, handler func(ctx context.Context, input In) (Out, error)) {
	AddToolWithContent(server, call, name, definition, func(ctx context.Context, input In) (Out, []mcp.Content, error) {
		output, err := handler(ctx, input)

		return output, nil, err
	})
}

func AddToolWithContent[N fmt.Stringer, In, Out any](server *mcp.Server, call Call[N], name N, definition ToolDefinition, handler func(ctx context.Context, input In) (Out, []mcp.Content, error)) {
	mcp.AddTool(server, definition.Tool, func(ctx context.Context, _ *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
		started := call.Now()

		output, extra, err := handler(ctx, input)

		failure := Failure{Tool: name.String(), Scope: definition.Scope, Grant: call.Grant}

		if err != nil {
			err = call.MapError(ctx, failure, err)
		}

		call.Recorder.MCPToolCalled(name, outcomeOf(err), call.Now().Sub(started))

		if err != nil {
			var zero Out

			return nil, zero, publicError(ctx, failure, err)
		}

		if len(extra) == 0 {
			return nil, output, nil
		}

		encoded, err := json.Marshal(output)
		if err != nil {
			var zero Out

			return nil, zero, fmt.Errorf("encode %s output: %w", name, err)
		}

		content := append([]mcp.Content{&mcp.TextContent{Text: string(encoded)}}, extra...)

		return &mcp.CallToolResult{Content: content}, output, nil
	})
}

type messageError struct {
	message string
	cause   error
}

func (e *messageError) Error() string {
	return e.message
}

func Public(message string) error {
	return &messageError{message: message}
}

func Unavailable(message string, cause error) error {
	return &messageError{message: message, cause: cause}
}

func Reject(err, sentinel error) error {
	return InvalidParams("%s", errs.Detail(err, sentinel))
}

func outcomeOf(err error) telemetry.ToolOutcome {
	switch {
	case err == nil:
		return telemetry.ToolOutcomeSuccess
	case errors.Is(err, ErrInvalidParams), errors.Is(err, errs.ErrNotAllowed), errors.Is(err, errs.ErrConflict):
		return telemetry.ToolOutcomeInvalidParams
	case errors.Is(err, errs.ErrNotFound):
		return telemetry.ToolOutcomeNotFound
	}

	return telemetry.ToolOutcomeError
}

func publicError(ctx context.Context, failure Failure, err error) error {
	var message *messageError

	switch {
	case errors.Is(err, ErrInvalidParams):
		return errors.New(errs.Detail(err, ErrInvalidParams))
	case errors.Is(err, errs.ErrNotFound):
		return errors.New("not found")
	case errors.Is(err, errs.ErrNotAllowed):
		return errors.New(errs.Detail(err, errs.ErrNotAllowed))
	case errors.Is(err, errs.ErrConflict):
		return errors.New(errs.Detail(err, errs.ErrConflict))
	case errors.As(err, &message):
		if message.cause != nil {
			slog.WarnContext(ctx, "mcp upstream unavailable", "tool", failure.Tool, "user_id", failure.Grant.User.ID, "grant_id", failure.Grant.GrantID, "err", message.cause)
		}

		return errors.New(message.message)
	case errors.Is(err, errs.ErrThrottled):
		return errors.New(err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return errors.New("the query took too long; narrow the date range or filters")
	}

	slog.ErrorContext(ctx, "mcp tool failed", "tool", failure.Tool, "user_id", failure.Grant.User.ID, "grant_id", failure.Grant.GrantID, "err", err)

	return errors.New("internal error")
}
