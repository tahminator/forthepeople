package metrics

import "github.com/tahminator/forthepeople/internal/telemetry"

var (
	syncsTotal = telemetry.NewCounterVec(
		"cal_syncs_total",
		"Account syncs, by trigger and outcome.",
		[]string{"trigger", "outcome"},
		telemetry.LabelValues(allSyncTriggers()),
		telemetry.LabelValues(allSyncOutcomes()),
	)

	calendarProviderRequestsTotal = telemetry.NewCounterVec(
		"cal_calendar_provider_requests_total",
		"Calendar provider calls, by operation and outcome.",
		[]string{"operation", "outcome"},
		telemetry.LabelValues(allProviderOperations()),
		telemetry.LabelValues(telemetry.AllCallOutcomes()),
	)

	scheduledSyncLastRun = telemetry.NewGauge(
		"cal_scheduled_sync_last_run_timestamp_seconds",
		"Unix time the last scheduled sync run finished.",
	)

	scheduledSyncAccounts = telemetry.NewGauge(
		"cal_scheduled_sync_last_run_accounts",
		"Accounts the last scheduled sync run covered.",
	)

	scheduledSyncFailures = telemetry.NewGauge(
		"cal_scheduled_sync_last_run_failures",
		"Accounts that failed in the last scheduled sync run.",
	)

	scheduledSyncDuration = telemetry.NewGauge(
		"cal_scheduled_sync_last_run_duration_seconds",
		"How long the last scheduled sync run took.",
	)

	eventWritesTotal = telemetry.NewCounterVec(
		"cal_event_writes_total",
		"Event writes, by operation and outcome.",
		[]string{"operation", "outcome"},
		telemetry.LabelValues(allEventWriteOperations()),
		telemetry.LabelValues(allEventWriteOutcomes()),
	)

	mcpToolCallsTotal = telemetry.NewCounterVec(
		"cal_mcp_tool_calls_total",
		"MCP tool calls, by tool and outcome.",
		[]string{"tool", "outcome"},
		telemetry.LabelValues(AllMCPTools()),
		telemetry.LabelValues(telemetry.AllToolOutcomes()),
	)

	mcpToolDuration = telemetry.NewHistogramVec(
		"cal_mcp_tool_duration_seconds",
		"MCP tool call latency, by tool.",
		[]string{"tool"},
		telemetry.LabelValues(AllMCPTools()),
	)
)
