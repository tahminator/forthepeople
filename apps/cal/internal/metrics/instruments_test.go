package metrics

import (
	"os"
	"slices"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

type seriesSnapshot struct {
	count   int
	nonZero int
}

var initialSeries map[string]seriesSnapshot

func TestMain(m *testing.M) {
	initialSeries = snapshotSeries()

	os.Exit(m.Run())
}

func snapshotSeries() map[string]seriesSnapshot {
	r := prometheus.NewRegistry()
	r.MustRegister(
		httpRequestsTotal,
		httpRequestDuration,
		loginsTotal,
		pushDeliveriesTotal,
		syncsTotal,
		calendarProviderRequestsTotal,
		scheduledSyncLastRun,
		scheduledSyncAccounts,
		scheduledSyncFailures,
		scheduledSyncDuration,
		eventWritesTotal,
		oauthTokenRequestsTotal,
		oauthClientRegistrationsTotal,
		oauthConsentsTotal,
		mcpToolCallsTotal,
		mcpToolDuration,
	)

	families, err := r.Gather()
	if err != nil {
		panic(err)
	}

	snapshot := make(map[string]seriesSnapshot, len(families))

	for _, family := range families {
		series := seriesSnapshot{count: len(family.GetMetric())}

		for _, metric := range family.GetMetric() {
			if metric.GetCounter().GetValue() != 0 || metric.GetGauge().GetValue() != 0 || metric.GetHistogram().GetSampleCount() != 0 {
				series.nonZero++
			}
		}

		snapshot[family.GetName()] = series
	}

	return snapshot
}

var expectedSeries = []struct {
	name      string
	collector prometheus.Collector
	count     int
}{
	{name: "cal_http_requests_total", collector: httpRequestsTotal, count: 210},
	{name: "cal_http_request_duration_seconds", collector: httpRequestDuration, count: 42},
	{name: "cal_logins_total", collector: loginsTotal, count: 4},
	{name: "cal_push_deliveries_total", collector: pushDeliveriesTotal, count: 3},
	{name: "cal_syncs_total", collector: syncsTotal, count: 10},
	{name: "cal_calendar_provider_requests_total", collector: calendarProviderRequestsTotal, count: 18},
	{name: "cal_scheduled_sync_last_run_timestamp_seconds", collector: scheduledSyncLastRun, count: 1},
	{name: "cal_scheduled_sync_last_run_accounts", collector: scheduledSyncAccounts, count: 1},
	{name: "cal_scheduled_sync_last_run_failures", collector: scheduledSyncFailures, count: 1},
	{name: "cal_scheduled_sync_last_run_duration_seconds", collector: scheduledSyncDuration, count: 1},
	{name: "cal_event_writes_total", collector: eventWritesTotal, count: 8},
	{name: "cal_oauth_token_requests_total", collector: oauthTokenRequestsTotal, count: 12},
	{name: "cal_oauth_client_registrations_total", collector: oauthClientRegistrationsTotal, count: 12},
	{name: "cal_oauth_consents_total", collector: oauthConsentsTotal, count: 2},
	{name: "cal_mcp_tool_calls_total", collector: mcpToolCallsTotal, count: 40},
	{name: "cal_mcp_tool_duration_seconds", collector: mcpToolDuration, count: 10},
}

func TestEveryLabelCombinationIsPreInitializedToZero(t *testing.T) {
	if len(initialSeries) != len(expectedSeries) {
		t.Fatalf("got %d metric families at startup, want %d", len(initialSeries), len(expectedSeries))
	}

	for _, tt := range expectedSeries {
		t.Run(tt.name, func(t *testing.T) {
			initial, ok := initialSeries[tt.name]
			if !ok {
				t.Fatal("metric family missing at startup")
			}

			if initial.count != tt.count {
				t.Errorf("got %d series at startup, want %d", initial.count, tt.count)
			}

			if initial.nonZero != 0 {
				t.Errorf("got %d non-zero series at startup, want 0", initial.nonZero)
			}
		})
	}
}

func TestSeriesCountsMatchLabelCombinations(t *testing.T) {
	for _, tt := range expectedSeries {
		t.Run(tt.name, func(t *testing.T) {
			if got := testutil.CollectAndCount(tt.collector, tt.name); got != tt.count {
				t.Fatalf("got %d series, want %d", got, tt.count)
			}
		})
	}
}

func TestCombinationsIsCartesianProduct(t *testing.T) {
	got := combinations([]string{"a", "b"}, []string{"x", "y", "z"})
	want := [][]string{{"a", "x"}, {"a", "y"}, {"a", "z"}, {"b", "x"}, {"b", "y"}, {"b", "z"}}

	if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
