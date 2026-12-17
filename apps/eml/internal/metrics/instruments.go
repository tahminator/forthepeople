package metrics

import "github.com/tahminator/forthepeople/internal/telemetry"

var (
	syncsTotal = telemetry.NewCounterVec(
		"eml_syncs_total",
		"Mailbox syncs, by trigger and outcome.",
		[]string{"trigger", "outcome"},
		telemetry.LabelValues(allSyncTriggers()),
		telemetry.LabelValues(allSyncOutcomes()),
	)

	mailProviderRequestsTotal = telemetry.NewCounterVec(
		"eml_mail_provider_requests_total",
		"Mail provider calls, by mailbox kind, operation and outcome.",
		[]string{"kind", "operation", "outcome"},
		telemetry.LabelValues(allProviderKinds()),
		telemetry.LabelValues(allProviderOperations()),
		telemetry.LabelValues(telemetry.AllCallOutcomes()),
	)

	scheduledSyncLastRun = telemetry.NewGauge(
		"eml_scheduled_sync_last_run_timestamp_seconds",
		"Unix time the last scheduled sync run finished.",
	)

	scheduledSyncMailboxes = telemetry.NewGauge(
		"eml_scheduled_sync_last_run_mailboxes",
		"Mailboxes the last scheduled sync run covered.",
	)

	scheduledSyncFailures = telemetry.NewGauge(
		"eml_scheduled_sync_last_run_failures",
		"Mailboxes that failed in the last scheduled sync run.",
	)

	scheduledSyncDuration = telemetry.NewGauge(
		"eml_scheduled_sync_last_run_duration_seconds",
		"How long the last scheduled sync run took.",
	)

	messagesSentTotal = telemetry.NewCounterVec(
		"eml_messages_sent_total",
		"Messages sent, by kind and outcome.",
		[]string{"kind", "outcome"},
		telemetry.LabelValues(allSendKinds()),
		telemetry.LabelValues(allSendOutcomes()),
	)

	unsubscribesTotal = telemetry.NewCounterVec(
		"eml_unsubscribes_total",
		"Unsubscribe attempts, by method and outcome.",
		[]string{"method", "outcome"},
		telemetry.LabelValues(allUnsubscribeMethods()),
		telemetry.LabelValues(allSendOutcomes()),
	)

	mcpToolCallsTotal = telemetry.NewCounterVec(
		"eml_mcp_tool_calls_total",
		"MCP tool calls, by tool and outcome.",
		[]string{"tool", "outcome"},
		telemetry.LabelValues(AllMCPTools()),
		telemetry.LabelValues(telemetry.AllToolOutcomes()),
	)

	mcpToolDuration = telemetry.NewHistogramVec(
		"eml_mcp_tool_duration_seconds",
		"MCP tool call latency, by tool.",
		[]string{"tool"},
		telemetry.LabelValues(AllMCPTools()),
	)
)
