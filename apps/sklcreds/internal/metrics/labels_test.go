package metrics

import (
	"testing"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

func TestMCPToolLabels(t *testing.T) {
	labels := telemetry.LabelValues(AllMCPTools())

	if len(labels) != int(ToolGetCredentials)+1 {
		t.Fatalf("got %d values, want %d", len(labels), int(ToolGetCredentials)+1)
	}

	if labels[0] != "get_credentials" {
		t.Errorf("label = %q, want get_credentials", labels[0])
	}

	for _, tool := range []MCPTool{-1, ToolGetCredentials + 1} {
		if got := tool.String(); got != "unknown" {
			t.Errorf("MCPTool(%d) = %q, want unknown", tool, got)
		}
	}
}
