package metrics

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

var registry = newRegistry()

var (
	httpRequestsTotal = newCounterVec(
		"eml_http_requests_total",
		"HTTP requests served, by route group, method and status class.",
		[]string{"group", "method", "status_class"},
		labelValues(allRouteGroups()),
		labelValues(allMethods()),
		labelValues(allStatusClasses()),
	)

	httpRequestDuration = newHistogramVec(
		"eml_http_request_duration_seconds",
		"HTTP request latency, by route group and method.",
		[]string{"group", "method"},
		labelValues(allRouteGroups()),
		labelValues(allMethods()),
	)

	httpRouteRequestsTotal = newDynamicCounterVec(
		"eml_http_route_requests_total",
		"HTTP requests served, by matched route pattern and status class.",
		[]string{"route", "status_class"},
	)

	httpRouteDuration = newDynamicHistogramVec(
		"eml_http_route_duration_seconds",
		"HTTP request latency, by matched route pattern.",
		[]string{"route"},
	)

	dbQueriesTotal = newDynamicCounterVec(
		"eml_db_queries_total",
		"Database queries and batches, by the repository method that issued them and outcome.",
		[]string{"method", "outcome"},
	)

	dbQueryDuration = newDynamicHistogramVec(
		"eml_db_query_duration_seconds",
		"Database query and batch latency, by the repository method that issued them.",
		[]string{"method"},
	)

	loginsTotal = newCounterVec(
		"eml_logins_total",
		"Google login attempts, by outcome.",
		[]string{"outcome"},
		labelValues(allLoginOutcomes()),
	)

	pushDeliveriesTotal = newCounterVec(
		"eml_push_deliveries_total",
		"Web Push deliveries, by outcome.",
		[]string{"outcome"},
		labelValues(allPushOutcomes()),
	)

	syncsTotal = newCounterVec(
		"eml_syncs_total",
		"Mailbox syncs, by trigger and outcome.",
		[]string{"trigger", "outcome"},
		labelValues(allSyncTriggers()),
		labelValues(allSyncOutcomes()),
	)

	mailProviderRequestsTotal = newCounterVec(
		"eml_mail_provider_requests_total",
		"Mail provider calls, by mailbox kind, operation and outcome.",
		[]string{"kind", "operation", "outcome"},
		labelValues(allProviderKinds()),
		labelValues(allProviderOperations()),
		labelValues(allCallOutcomes()),
	)

	scheduledSyncLastRun = newGauge(
		"eml_scheduled_sync_last_run_timestamp_seconds",
		"Unix time the last scheduled sync run finished.",
	)

	scheduledSyncMailboxes = newGauge(
		"eml_scheduled_sync_last_run_mailboxes",
		"Mailboxes the last scheduled sync run covered.",
	)

	scheduledSyncFailures = newGauge(
		"eml_scheduled_sync_last_run_failures",
		"Mailboxes that failed in the last scheduled sync run.",
	)

	scheduledSyncDuration = newGauge(
		"eml_scheduled_sync_last_run_duration_seconds",
		"How long the last scheduled sync run took.",
	)

	messagesSentTotal = newCounterVec(
		"eml_messages_sent_total",
		"Messages sent, by kind and outcome.",
		[]string{"kind", "outcome"},
		labelValues(allSendKinds()),
		labelValues(allSendOutcomes()),
	)

	oauthTokenRequestsTotal = newCounterVec(
		"eml_oauth_token_requests_total",
		"OAuth token endpoint requests, by grant type and outcome.",
		[]string{"grant_type", "outcome"},
		labelValues(allOAuthGrantTypes()),
		labelValues(allOAuthOutcomes()),
	)

	oauthClientRegistrationsTotal = newCounterVec(
		"eml_oauth_client_registrations_total",
		"OAuth client registrations and metadata document fetches, by source and outcome.",
		[]string{"source", "outcome"},
		labelValues(allClientSources()),
		labelValues(allOAuthOutcomes()),
	)

	oauthConsentsTotal = newCounterVec(
		"eml_oauth_consents_total",
		"OAuth consent decisions.",
		[]string{"decision"},
		labelValues(allConsentDecisions()),
	)

	mcpToolCallsTotal = newCounterVec(
		"eml_mcp_tool_calls_total",
		"MCP tool calls, by tool and outcome.",
		[]string{"tool", "outcome"},
		labelValues(AllMCPTools()),
		labelValues(allToolOutcomes()),
	)

	mcpToolDuration = newHistogramVec(
		"eml_mcp_tool_duration_seconds",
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
