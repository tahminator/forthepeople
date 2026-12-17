package metrics

import (
	"time"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

const (
	namespace         = "cal"
	RepositoryPackage = "github.com/tahminator/forthepeople/apps/cal/internal/repository/postgres"
)

const RouteGroupEmbed telemetry.RouteGroup = "embed"

var shared = telemetry.NewPrometheus(namespace, append(telemetry.StandardRouteGroups(), RouteGroupEmbed))

type Recorder interface {
	telemetry.Recorder
	SyncFinished(trigger SyncTrigger, outcome SyncOutcome)
	ScheduledSyncFinished(accounts, failures int, elapsed time.Duration)
	CalendarProviderRequested(operation ProviderOperation, outcome telemetry.CallOutcome)
	EventWritten(operation EventWriteOperation, outcome EventWriteOutcome)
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

func (Prometheus) ScheduledSyncFinished(accounts, failures int, elapsed time.Duration) {
	scheduledSyncLastRun.SetToCurrentTime()
	scheduledSyncAccounts.Set(float64(accounts))
	scheduledSyncFailures.Set(float64(failures))
	scheduledSyncDuration.Set(elapsed.Seconds())
}

func (Prometheus) CalendarProviderRequested(operation ProviderOperation, outcome telemetry.CallOutcome) {
	calendarProviderRequestsTotal.WithLabelValues(operation.String(), outcome.String()).Inc()
}

func (Prometheus) EventWritten(operation EventWriteOperation, outcome EventWriteOutcome) {
	eventWritesTotal.WithLabelValues(operation.String(), outcome.String()).Inc()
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

func (Noop) CalendarProviderRequested(ProviderOperation, telemetry.CallOutcome) {}

func (Noop) EventWritten(EventWriteOperation, EventWriteOutcome) {}

func (Noop) MCPToolCalled(MCPTool, telemetry.ToolOutcome, time.Duration) {}
