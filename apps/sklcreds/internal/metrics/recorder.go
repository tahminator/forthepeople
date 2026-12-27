package metrics

import (
	"time"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

const (
	namespace         = "sklcreds"
	RepositoryPackage = "github.com/tahminator/forthepeople/apps/sklcreds/internal/repository/postgres"
)

var shared = telemetry.NewPrometheus(namespace, telemetry.StandardRouteGroups())

type Recorder interface {
	telemetry.Recorder
	MCPToolCalled(tool MCPTool, outcome telemetry.ToolOutcome, elapsed time.Duration)
}

type Prometheus struct {
	telemetry.Prometheus
}

func NewPrometheus() Prometheus {
	return Prometheus{Prometheus: shared}
}

func (Prometheus) MCPToolCalled(tool MCPTool, outcome telemetry.ToolOutcome, elapsed time.Duration) {
	mcpToolCallsTotal.WithLabelValues(tool.String(), outcome.String()).Inc()
	mcpToolDuration.WithLabelValues(tool.String()).Observe(elapsed.Seconds())
}

type Noop struct {
	telemetry.Noop
}

func (Noop) MCPToolCalled(MCPTool, telemetry.ToolOutcome, time.Duration) {}
