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

func TestMailProviderRequestedIncrementsKindOperationAndOutcome(t *testing.T) {
	target := watch(`provider{kind="imap",operation="modify",outcome="error"}`, mailProviderRequestsTotal.WithLabelValues("imap", "modify", "error"), 1)
	other := watch(`provider{kind="google",operation="modify",outcome="error"}`, mailProviderRequestsTotal.WithLabelValues("google", "modify", "error"), 0)

	Prometheus{}.MailProviderRequested(ProviderKindIMAP, ProviderOperationModify, telemetry.CallError)

	assertDeltas(t, target, other)
}

func TestUnsubscribedIncrementsMethodAndOutcome(t *testing.T) {
	target := watch(`unsubscribes{method="one_click",outcome="error"}`, unsubscribesTotal.WithLabelValues("one_click", "error"), 1)
	other := watch(`unsubscribes{method="email",outcome="error"}`, unsubscribesTotal.WithLabelValues("email", "error"), 0)

	Prometheus{}.Unsubscribed(UnsubscribeOneClick, SendOutcomeError)

	assertDeltas(t, target, other)
}

func TestScheduledSyncFinishedSetsGauges(t *testing.T) {
	Prometheus{}.ScheduledSyncFinished(7, 2, 1500*time.Millisecond)

	if got := testutil.ToFloat64(scheduledSyncMailboxes); got != 7 {
		t.Errorf("mailboxes: got %v, want 7", got)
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
