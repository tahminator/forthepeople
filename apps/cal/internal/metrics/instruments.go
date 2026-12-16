package metrics

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

var registry = newRegistry()

var (
	httpRequestsTotal = newCounterVec(
		"cal_http_requests_total",
		"HTTP requests served, by route group, method and status class.",
		[]string{"group", "method", "status_class"},
		labelValues(allRouteGroups()),
		labelValues(allMethods()),
		labelValues(allStatusClasses()),
	)

	httpRequestDuration = newHistogramVec(
		"cal_http_request_duration_seconds",
		"HTTP request latency, by route group and method.",
		[]string{"group", "method"},
		labelValues(allRouteGroups()),
		labelValues(allMethods()),
	)

	httpRouteRequestsTotal = newDynamicCounterVec(
		"cal_http_route_requests_total",
		"HTTP requests served, by matched route pattern and status class.",
		[]string{"route", "status_class"},
	)

	httpRouteDuration = newDynamicHistogramVec(
		"cal_http_route_duration_seconds",
		"HTTP request latency, by matched route pattern.",
		[]string{"route"},
	)

	dbQueriesTotal = newDynamicCounterVec(
		"cal_db_queries_total",
		"Database queries and batches, by the repository method that issued them and outcome.",
		[]string{"method", "outcome"},
	)

	dbQueryDuration = newDynamicHistogramVec(
		"cal_db_query_duration_seconds",
		"Database query and batch latency, by the repository method that issued them.",
		[]string{"method"},
	)

	loginsTotal = newCounterVec(
		"cal_logins_total",
		"Google login attempts, by outcome.",
		[]string{"outcome"},
		labelValues(allLoginOutcomes()),
	)

	pushDeliveriesTotal = newCounterVec(
		"cal_push_deliveries_total",
		"Web Push deliveries, by outcome.",
		[]string{"outcome"},
		labelValues(allPushOutcomes()),
	)

	syncsTotal = newCounterVec(
		"cal_syncs_total",
		"Account syncs, by trigger and outcome.",
		[]string{"trigger", "outcome"},
		labelValues(allSyncTriggers()),
		labelValues(allSyncOutcomes()),
	)

	calendarProviderRequestsTotal = newCounterVec(
		"cal_calendar_provider_requests_total",
		"Calendar provider calls, by operation and outcome.",
		[]string{"operation", "outcome"},
		labelValues(allProviderOperations()),
		labelValues(allCallOutcomes()),
	)

	scheduledSyncLastRun = newGauge(
		"cal_scheduled_sync_last_run_timestamp_seconds",
		"Unix time the last scheduled sync run finished.",
	)

	scheduledSyncAccounts = newGauge(
		"cal_scheduled_sync_last_run_accounts",
		"Accounts the last scheduled sync run covered.",
	)

	scheduledSyncFailures = newGauge(
		"cal_scheduled_sync_last_run_failures",
		"Accounts that failed in the last scheduled sync run.",
	)

	scheduledSyncDuration = newGauge(
		"cal_scheduled_sync_last_run_duration_seconds",
		"How long the last scheduled sync run took.",
	)

	eventWritesTotal = newCounterVec(
		"cal_event_writes_total",
		"Event writes, by operation and outcome.",
		[]string{"operation", "outcome"},
		labelValues(allEventWriteOperations()),
		labelValues(allEventWriteOutcomes()),
	)

	oauthTokenRequestsTotal = newCounterVec(
		"cal_oauth_token_requests_total",
		"OAuth token endpoint requests, by grant type and outcome.",
		[]string{"grant_type", "outcome"},
		labelValues(allOAuthGrantTypes()),
		labelValues(allOAuthOutcomes()),
	)

	oauthClientRegistrationsTotal = newCounterVec(
		"cal_oauth_client_registrations_total",
		"OAuth client registrations and metadata document fetches, by source and outcome.",
		[]string{"source", "outcome"},
		labelValues(allClientSources()),
		labelValues(allOAuthOutcomes()),
	)

	oauthConsentsTotal = newCounterVec(
		"cal_oauth_consents_total",
		"OAuth consent decisions.",
		[]string{"decision"},
		labelValues(allConsentDecisions()),
	)

	mcpToolCallsTotal = newCounterVec(
		"cal_mcp_tool_calls_total",
		"MCP tool calls, by tool and outcome.",
		[]string{"tool", "outcome"},
		labelValues(AllMCPTools()),
		labelValues(allToolOutcomes()),
	)

	mcpToolDuration = newHistogramVec(
		"cal_mcp_tool_duration_seconds",
		"MCP tool call latency, by tool.",
		[]string{"tool"},
		labelValues(AllMCPTools()),
	)
)

func newRegistry() *prometheus.Registry {
	r := prometheus.NewRegistry()

	r.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	return r
}

func newCounterVec(name, help string, labels []string, values ...[]string) *prometheus.CounterVec {
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)

	for _, combination := range combinations(values...) {
		vec.WithLabelValues(combination...)
	}

	registry.MustRegister(vec)

	return vec
}

func newHistogramVec(name, help string, labels []string, values ...[]string) *prometheus.HistogramVec {
	vec := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: name, Help: help}, labels)

	for _, combination := range combinations(values...) {
		vec.WithLabelValues(combination...)
	}

	registry.MustRegister(vec)

	return vec
}

func newGauge(name, help string) prometheus.Gauge {
	gauge := prometheus.NewGauge(prometheus.GaugeOpts{Name: name, Help: help})

	registry.MustRegister(gauge)

	return gauge
}

func newDynamicCounterVec(name, help string, labels []string) *prometheus.CounterVec {
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)

	registry.MustRegister(vec)

	return vec
}

func newDynamicHistogramVec(name, help string, labels []string) *prometheus.HistogramVec {
	vec := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: name, Help: help}, labels)

	registry.MustRegister(vec)

	return vec
}

func labelValues[T fmt.Stringer](values []T) []string {
	labels := make([]string, len(values))

	for i, value := range values {
		labels[i] = value.String()
	}

	return labels
}

func combinations(sets ...[]string) [][]string {
	result := [][]string{{}}

	for _, set := range sets {
		var next [][]string

		for _, prefix := range result {
			for _, value := range set {
				next = append(next, append(append([]string{}, prefix...), value))
			}
		}

		result = next
	}

	return result
}
