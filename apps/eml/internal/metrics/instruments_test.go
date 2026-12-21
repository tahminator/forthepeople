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
		syncsTotal,
		mailProviderRequestsTotal,
		scheduledSyncLastRun,
		scheduledSyncMailboxes,
		scheduledSyncFailures,
		scheduledSyncDuration,
		messagesSentTotal,
		unsubscribesTotal,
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
	{name: "eml_syncs_total", collector: syncsTotal, count: 10},
	{name: "eml_mail_provider_requests_total", collector: mailProviderRequestsTotal, count: 20},
	{name: "eml_scheduled_sync_last_run_timestamp_seconds", collector: scheduledSyncLastRun, count: 1},
	{name: "eml_scheduled_sync_last_run_mailboxes", collector: scheduledSyncMailboxes, count: 1},
	{name: "eml_scheduled_sync_last_run_failures", collector: scheduledSyncFailures, count: 1},
	{name: "eml_scheduled_sync_last_run_duration_seconds", collector: scheduledSyncDuration, count: 1},
	{name: "eml_messages_sent_total", collector: messagesSentTotal, count: 8},
	{name: "eml_unsubscribes_total", collector: unsubscribesTotal, count: 6},
	{name: "eml_mcp_tool_calls_total", collector: mcpToolCallsTotal, count: 56},
	{name: "eml_mcp_tool_duration_seconds", collector: mcpToolDuration, count: 14},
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
