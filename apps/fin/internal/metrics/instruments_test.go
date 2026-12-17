package metrics

import (
	"os"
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
		providerRequestsTotal,
		providerRequestDuration,
		syncsTotal,
		syncDuration,
		scheduledRunsTotal,
		scheduledRunDuration,
		scheduledRunFailedConnections,
		scheduledRunLastTimestamp,
		scheduledRunLastSuccessTimestamp,
		budgetAlertsTotal,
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
	{name: "fin_provider_requests_total", collector: providerRequestsTotal, count: 20},
	{name: "fin_provider_request_duration_seconds", collector: providerRequestDuration, count: 20},
	{name: "fin_syncs_total", collector: syncsTotal, count: 24},
	{name: "fin_sync_duration_seconds", collector: syncDuration, count: 6},
	{name: "fin_mcp_tool_calls_total", collector: mcpToolCallsTotal, count: 72},
	{name: "fin_mcp_tool_duration_seconds", collector: mcpToolDuration, count: 18},
	{name: "fin_scheduled_sync_runs_total", collector: scheduledRunsTotal, count: 3},
	{name: "fin_scheduled_sync_duration_seconds", collector: scheduledRunDuration, count: 1},
	{name: "fin_scheduled_sync_last_run_failed_connections", collector: scheduledRunFailedConnections, count: 1},
	{name: "fin_scheduled_sync_last_run_timestamp_seconds", collector: scheduledRunLastTimestamp, count: 1},
	{name: "fin_scheduled_sync_last_success_timestamp_seconds", collector: scheduledRunLastSuccessTimestamp, count: 1},
	{name: "fin_budget_alerts_total", collector: budgetAlertsTotal, count: 1},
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
