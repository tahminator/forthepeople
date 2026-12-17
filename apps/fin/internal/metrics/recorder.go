package metrics

import (
	"time"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

const (
	namespace         = "fin"
	RepositoryPackage = "github.com/tahminator/forthepeople/apps/fin/internal/repository/postgres"
)

var shared = telemetry.NewPrometheus(namespace, telemetry.StandardRouteGroups())

type ScheduledRun struct {
	Outcome           ScheduledRunOutcome
	FailedConnections int
	Elapsed           time.Duration
	FinishedAt        time.Time
}

type Recorder interface {
	telemetry.Recorder
	ProviderCalled(provider Provider, operation ProviderOperation, outcome telemetry.CallOutcome, elapsed time.Duration)
	ConnectionSynced(trigger SyncTrigger, outcome SyncOutcome, elapsed time.Duration)
	ScheduledRunFinished(run ScheduledRun)
	MCPToolCalled(tool MCPTool, outcome telemetry.ToolOutcome, elapsed time.Duration)
	BudgetAlerted()
}

type Prometheus struct {
	telemetry.Prometheus
}

func NewPrometheus() Prometheus {
	return Prometheus{Prometheus: shared}
}

func (Prometheus) ProviderCalled(provider Provider, operation ProviderOperation, outcome telemetry.CallOutcome, elapsed time.Duration) {
	providerRequestsTotal.WithLabelValues(provider.String(), operation.String(), outcome.String()).Inc()
	providerRequestDuration.WithLabelValues(provider.String(), operation.String(), outcome.String()).Observe(elapsed.Seconds())
}

func (Prometheus) ConnectionSynced(trigger SyncTrigger, outcome SyncOutcome, elapsed time.Duration) {
	syncsTotal.WithLabelValues(trigger.String(), outcome.String()).Inc()
	syncDuration.WithLabelValues(trigger.String()).Observe(elapsed.Seconds())
}

func (Prometheus) ScheduledRunFinished(run ScheduledRun) {
	scheduledRunsTotal.WithLabelValues(run.Outcome.String()).Inc()
	scheduledRunDuration.Observe(run.Elapsed.Seconds())
	scheduledRunFailedConnections.Set(float64(run.FailedConnections))
	scheduledRunLastTimestamp.Set(unixSeconds(run.FinishedAt))

	if run.Outcome == ScheduledRunSuccess {
		scheduledRunLastSuccessTimestamp.Set(unixSeconds(run.FinishedAt))
	}
}

func (Prometheus) MCPToolCalled(tool MCPTool, outcome telemetry.ToolOutcome, elapsed time.Duration) {
	mcpToolCallsTotal.WithLabelValues(tool.String(), outcome.String()).Inc()
	mcpToolDuration.WithLabelValues(tool.String()).Observe(elapsed.Seconds())
}

func (Prometheus) BudgetAlerted() {
	budgetAlertsTotal.Inc()
}

type Noop struct {
	telemetry.Noop
}

func (Noop) ProviderCalled(Provider, ProviderOperation, telemetry.CallOutcome, time.Duration) {}

func (Noop) ConnectionSynced(SyncTrigger, SyncOutcome, time.Duration) {}

func (Noop) ScheduledRunFinished(ScheduledRun) {}

func (Noop) MCPToolCalled(MCPTool, telemetry.ToolOutcome, time.Duration) {}

func (Noop) BudgetAlerted() {}

func unixSeconds(t time.Time) float64 {
	return float64(t.UnixNano()) / float64(time.Second)
}
