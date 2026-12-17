package telemetry

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var registry = newRegistry()

func newRegistry() *prometheus.Registry {
	r := prometheus.NewRegistry()

	r.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	return r
}

func Handler() http.Handler {
	return promhttp.HandlerFor(registry, promhttp.HandlerOpts{Registry: registry})
}

func Register(collector prometheus.Collector) {
	registry.MustRegister(collector)
}

func NewCounterVec(name, help string, labels []string, values ...[]string) *prometheus.CounterVec {
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)

	for _, combination := range combinations(values...) {
		vec.WithLabelValues(combination...)
	}

	registry.MustRegister(vec)

	return vec
}

func NewHistogramVec(name, help string, labels []string, values ...[]string) *prometheus.HistogramVec {
	vec := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: name, Help: help}, labels)

	for _, combination := range combinations(values...) {
		vec.WithLabelValues(combination...)
	}

	registry.MustRegister(vec)

	return vec
}

func NewDynamicCounterVec(name, help string, labels []string) *prometheus.CounterVec {
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)

	registry.MustRegister(vec)

	return vec
}

func NewDynamicHistogramVec(name, help string, labels []string) *prometheus.HistogramVec {
	vec := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: name, Help: help}, labels)

	registry.MustRegister(vec)

	return vec
}

func NewHistogram(name, help string, buckets []float64) prometheus.Histogram {
	histogram := prometheus.NewHistogram(prometheus.HistogramOpts{Name: name, Help: help, Buckets: buckets})

	registry.MustRegister(histogram)

	return histogram
}

func NewCounter(name, help string) prometheus.Counter {
	counter := prometheus.NewCounter(prometheus.CounterOpts{Name: name, Help: help})

	registry.MustRegister(counter)

	return counter
}

func NewGauge(name, help string) prometheus.Gauge {
	gauge := prometheus.NewGauge(prometheus.GaugeOpts{Name: name, Help: help})

	registry.MustRegister(gauge)

	return gauge
}

func LabelValues[T fmt.Stringer](values []T) []string {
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
