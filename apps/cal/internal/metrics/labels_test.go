package metrics

import (
	"testing"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

func TestEnumLabels(t *testing.T) {
	tests := []struct {
		name       string
		labels     []string
		declared   int
		outOfRange []string
	}{
		{
			name:       "MCPTool",
			labels:     telemetry.LabelValues(AllMCPTools()),
			declared:   int(ToolRespondToEvent) + 1,
			outOfRange: []string{MCPTool(-1).String(), (ToolRespondToEvent + 1).String()},
		},
		{
			name:       "EventWriteOperation",
			labels:     telemetry.LabelValues(allEventWriteOperations()),
			declared:   int(EventWriteRespond) + 1,
			outOfRange: []string{EventWriteOperation(-1).String(), (EventWriteRespond + 1).String()},
		},
		{
			name:       "EventWriteOutcome",
			labels:     telemetry.LabelValues(allEventWriteOutcomes()),
			declared:   int(EventWriteOutcomeError) + 1,
			outOfRange: []string{EventWriteOutcome(-1).String(), (EventWriteOutcomeError + 1).String()},
		},
		{
			name:       "SyncTrigger",
			labels:     telemetry.LabelValues(allSyncTriggers()),
			declared:   int(SyncTriggerScheduled) + 1,
			outOfRange: []string{SyncTrigger(-1).String(), (SyncTriggerScheduled + 1).String()},
		},
		{
			name:       "SyncOutcome",
			labels:     telemetry.LabelValues(allSyncOutcomes()),
			declared:   int(SyncSkipped) + 1,
			outOfRange: []string{SyncOutcome(-1).String(), (SyncSkipped + 1).String()},
		},
		{
			name:       "ProviderOperation",
			labels:     telemetry.LabelValues(allProviderOperations()),
			declared:   int(ProviderOperationTaskWrite) + 1,
			outOfRange: []string{ProviderOperation(-1).String(), (ProviderOperationTaskWrite + 1).String()},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name+" lists every declared constant", func(t *testing.T) {
			if len(tt.labels) != tt.declared {
				t.Fatalf("got %d values, want %d", len(tt.labels), tt.declared)
			}
		})

		t.Run(tt.name+" labels are unique and known", func(t *testing.T) {
			seen := make(map[string]bool, len(tt.labels))

			for _, label := range tt.labels {
				if label == "" || label == "unknown" {
					t.Errorf("declared constant has label %q", label)
				}

				if seen[label] {
					t.Errorf("duplicate label %q", label)
				}

				seen[label] = true
			}
		})

		t.Run(tt.name+" out of range is unknown", func(t *testing.T) {
			for _, label := range tt.outOfRange {
				if label != "unknown" {
					t.Errorf("got %q, want %q", label, "unknown")
				}
			}
		})
	}
}
