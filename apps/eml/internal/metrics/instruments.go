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
