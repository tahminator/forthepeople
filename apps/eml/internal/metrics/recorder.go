package metrics

import (
	"time"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

const (
	namespace         = "eml"
	RepositoryPackage = "github.com/tahminator/forthepeople/apps/eml/internal/repository/postgres"
)

var shared = telemetry.NewPrometheus(namespace, telemetry.StandardRouteGroups())

type Recorder interface {
	telemetry.Recorder
	SyncFinished(trigger SyncTrigger, outcome SyncOutcome)
	ScheduledSyncFinished(mailboxes, failures int, elapsed time.Duration)
	MailProviderRequested(kind ProviderKind, operation ProviderOperation, outcome telemetry.CallOutcome)
	MessageSent(kind SendKind, outcome SendOutcome)
	Unsubscribed(method UnsubscribeMethod, outcome SendOutcome)
	MCPToolCalled(tool MCPTool, outcome telemetry.ToolOutcome, elapsed time.Duration)
}

type Prometheus struct {
	telemetry.Prometheus
}

func NewPrometheus() Prometheus {
	return Prometheus{Prometheus: shared}
}

func (Prometheus) SyncFinished(trigger SyncTrigger, outcome SyncOutcome) {
	syncsTotal.WithLabelValues(trigger.String(), outcome.String()).Inc()
}

func (Prometheus) ScheduledSyncFinished(mailboxes, failures int, elapsed time.Duration) {
	scheduledSyncLastRun.SetToCurrentTime()
	scheduledSyncMailboxes.Set(float64(mailboxes))
	scheduledSyncFailures.Set(float64(failures))
	scheduledSyncDuration.Set(elapsed.Seconds())
}

func (Prometheus) MailProviderRequested(kind ProviderKind, operation ProviderOperation, outcome telemetry.CallOutcome) {
	mailProviderRequestsTotal.WithLabelValues(kind.String(), operation.String(), outcome.String()).Inc()
}

func (Prometheus) MessageSent(kind SendKind, outcome SendOutcome) {
	messagesSentTotal.WithLabelValues(kind.String(), outcome.String()).Inc()
}

func (Prometheus) Unsubscribed(method UnsubscribeMethod, outcome SendOutcome) {
	unsubscribesTotal.WithLabelValues(method.String(), outcome.String()).Inc()
}

func (Prometheus) MCPToolCalled(tool MCPTool, outcome telemetry.ToolOutcome, elapsed time.Duration) {
	mcpToolCallsTotal.WithLabelValues(tool.String(), outcome.String()).Inc()
	mcpToolDuration.WithLabelValues(tool.String()).Observe(elapsed.Seconds())
}

type Noop struct {
	telemetry.Noop
}

func (Noop) SyncFinished(SyncTrigger, SyncOutcome) {}

func (Noop) ScheduledSyncFinished(int, int, time.Duration) {}

func (Noop) MailProviderRequested(ProviderKind, ProviderOperation, telemetry.CallOutcome) {}

func (Noop) MessageSent(SendKind, SendOutcome) {}

func (Noop) Unsubscribed(UnsubscribeMethod, SendOutcome) {}

func (Noop) MCPToolCalled(MCPTool, telemetry.ToolOutcome, time.Duration) {}
