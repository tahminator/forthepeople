package metrics

import "github.com/tahminator/forthepeople/internal/telemetry"

var (
	mcpToolCallsTotal = telemetry.NewCounterVec(
		"sklcreds_mcp_tool_calls_total",
		"MCP tool calls, by tool and outcome.",
		[]string{"tool", "outcome"},
		telemetry.LabelValues(AllMCPTools()),
		telemetry.LabelValues(telemetry.AllToolOutcomes()),
	)

	mcpToolDuration = telemetry.NewHistogramVec(
		"sklcreds_mcp_tool_duration_seconds",
		"MCP tool call latency, by tool.",
		[]string{"tool"},
		telemetry.LabelValues(AllMCPTools()),
	)
)
