package metrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

func TestMCPToolCalledIncrementsToolAndOutcome(t *testing.T) {
	target := mcpToolCallsTotal.WithLabelValues("get_now_playing", "not_found")
	other := mcpToolCallsTotal.WithLabelValues("get_now_playing", "success")
	targetBefore, otherBefore := testutil.ToFloat64(target), testutil.ToFloat64(other)

	Prometheus{}.MCPToolCalled(ToolGetNowPlaying, telemetry.ToolOutcomeNotFound, 20*time.Millisecond)

	if got := testutil.ToFloat64(target) - targetBefore; got != 1 {
		t.Errorf("not_found delta = %v, want 1", got)
	}

	if got := testutil.ToFloat64(other) - otherBefore; got != 0 {
		t.Errorf("success delta = %v, want 0", got)
	}
}
