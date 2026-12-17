package metrics

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

var (
	providerRequestsTotal = telemetry.NewCounterVec(
		"fin_provider_requests_total",
		"Calls to the account aggregation provider, by provider, operation and outcome.",
		[]string{"provider", "operation", "outcome"},
		telemetry.LabelValues(allProviders()),
		telemetry.LabelValues(allProviderOperations()),
		telemetry.LabelValues(telemetry.AllCallOutcomes()),
	)

	providerRequestDuration = telemetry.NewHistogramVec(
		"fin_provider_request_duration_seconds",
		"Latency of calls to the account aggregation provider.",
		[]string{"provider", "operation", "outcome"},
		telemetry.LabelValues(allProviders()),
		telemetry.LabelValues(allProviderOperations()),
		telemetry.LabelValues(telemetry.AllCallOutcomes()),
	)

	syncsTotal = telemetry.NewCounterVec(
		"fin_syncs_total",
		"Connection syncs, by trigger and outcome.",
		[]string{"trigger", "outcome"},
		telemetry.LabelValues(allSyncTriggers()),
		telemetry.LabelValues(allSyncOutcomes()),
	)

	syncDuration = telemetry.NewHistogramVec(
		"fin_sync_duration_seconds",
		"Connection sync latency, by trigger.",
		[]string{"trigger"},
		telemetry.LabelValues(allSyncTriggers()),
	)

	scheduledRunsTotal = telemetry.NewCounterVec(
		"fin_scheduled_sync_runs_total",
		"Scheduled sync runs, by outcome.",
		[]string{"outcome"},
		telemetry.LabelValues(allScheduledRunOutcomes()),
	)

	scheduledRunDuration = telemetry.NewHistogram(
		"fin_scheduled_sync_duration_seconds",
		"Duration of scheduled sync runs.",
		prometheus.ExponentialBuckets(1, 2, 12),
	)

	scheduledRunFailedConnections = telemetry.NewGauge(
		"fin_scheduled_sync_last_run_failed_connections",
		"Connections that failed during the last scheduled sync run.",
	)

	scheduledRunLastTimestamp = telemetry.NewGauge(
		"fin_scheduled_sync_last_run_timestamp_seconds",
		"Unix time the last scheduled sync run finished.",
	)

	mcpToolCallsTotal = telemetry.NewCounterVec(
		"fin_mcp_tool_calls_total",
		"MCP tool calls, by tool and outcome.",
		[]string{"tool", "outcome"},
		telemetry.LabelValues(AllMCPTools()),
		telemetry.LabelValues(telemetry.AllToolOutcomes()),
	)

	mcpToolDuration = telemetry.NewHistogramVec(
		"fin_mcp_tool_duration_seconds",
		"MCP tool call latency, by tool.",
		[]string{"tool"},
		telemetry.LabelValues(AllMCPTools()),
	)

	scheduledRunLastSuccessTimestamp = telemetry.NewGauge(
		"fin_scheduled_sync_last_success_timestamp_seconds",
		"Unix time the last fully successful scheduled sync run finished.",
	)

	budgetAlertsTotal = telemetry.NewCounter(
		"fin_budget_alerts_total",
		"Budgets that went over for the first time in their period.",
	)
)
