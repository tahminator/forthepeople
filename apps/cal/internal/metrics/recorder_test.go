package metrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

type counterDelta struct {
	name    string
	counter prometheus.Counter
	before  float64
	want    float64
}

func watch(name string, counter prometheus.Counter, want float64) *counterDelta {
	return &counterDelta{name: name, counter: counter, before: testutil.ToFloat64(counter), want: want}
}

func assertDeltas(t *testing.T, deltas ...*counterDelta) {
	t.Helper()

	for _, d := range deltas {
		if got := testutil.ToFloat64(d.counter) - d.before; got != d.want {
			t.Errorf("%s: got delta %v, want %v", d.name, got, d.want)
		}
	}
}

func TestSyncFinishedIncrementsTriggerAndOutcome(t *testing.T) {
	target := watch(`syncs{trigger="scheduled",outcome="needs_reauth"}`, syncsTotal.WithLabelValues("scheduled", "needs_reauth"), 1)
	other := watch(`syncs{trigger="manual",outcome="needs_reauth"}`, syncsTotal.WithLabelValues("manual", "needs_reauth"), 0)

	Prometheus{}.SyncFinished(SyncTriggerScheduled, SyncNeedsReauth)

	assertDeltas(t, target, other)
}

func TestCalendarProviderRequestedIncrementsOperationAndOutcome(t *testing.T) {
	target := watch(`provider{operation="sync",outcome="error"}`, calendarProviderRequestsTotal.WithLabelValues("sync", "error"), 1)
	other := watch(`provider{operation="events",outcome="error"}`, calendarProviderRequestsTotal.WithLabelValues("events", "error"), 0)

	Prometheus{}.CalendarProviderRequested(ProviderOperationSync, telemetry.CallError)

	assertDeltas(t, target, other)
}

func TestEventWrittenIncrementsOperationAndOutcome(t *testing.T) {
	target := watch(`writes{operation="create",outcome="success"}`, eventWritesTotal.WithLabelValues("create", "success"), 1)
	other := watch(`writes{operation="update",outcome="success"}`, eventWritesTotal.WithLabelValues("update", "success"), 0)

	Prometheus{}.EventWritten(EventWriteCreate, EventWriteOutcomeSuccess)

	assertDeltas(t, target, other)
}

func TestScheduledSyncFinishedSetsGauges(t *testing.T) {
	Prometheus{}.ScheduledSyncFinished(7, 2, 1500*time.Millisecond)

	if got := testutil.ToFloat64(scheduledSyncAccounts); got != 7 {
		t.Errorf("accounts: got %v, want 7", got)
	}

	if got := testutil.ToFloat64(scheduledSyncFailures); got != 2 {
		t.Errorf("failures: got %v, want 2", got)
	}

	if got := testutil.ToFloat64(scheduledSyncDuration); got != 1.5 {
		t.Errorf("duration: got %v, want 1.5", got)
	}

	if got := testutil.ToFloat64(scheduledSyncLastRun); got == 0 {
		t.Error("last run timestamp not set")
	}
}
