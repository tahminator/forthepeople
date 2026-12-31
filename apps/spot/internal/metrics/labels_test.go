package metrics

import (
	"testing"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

func TestMCPToolLabels(t *testing.T) {
	labels := telemetry.LabelValues(AllMCPTools())

	if len(labels) != int(ToolTransferPlayback)+1 {
		t.Fatalf("got %d values, want %d", len(labels), int(ToolTransferPlayback)+1)
	}

	if labels[0] != "get_now_playing" {
		t.Errorf("label = %q, want get_now_playing", labels[0])
	}

	for _, tool := range []MCPTool{-1, ToolTransferPlayback + 1} {
		if got := tool.String(); got != "unknown" {
			t.Errorf("MCPTool(%d) = %q, want unknown", tool, got)
		}
	}
}
