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
			name:       "SyncTrigger",
			labels:     telemetry.LabelValues(allSyncTriggers()),
			declared:   int(SyncTriggerMCP) + 1,
			outOfRange: []string{SyncTrigger(-1).String(), (SyncTriggerMCP + 1).String()},
		},
		{
			name:       "SyncOutcome",
			labels:     telemetry.LabelValues(allSyncOutcomes()),
			declared:   int(SyncOutcomeThrottled) + 1,
			outOfRange: []string{SyncOutcome(-1).String(), (SyncOutcomeThrottled + 1).String()},
		},
		{
			name:       "ScheduledRunOutcome",
			labels:     telemetry.LabelValues(allScheduledRunOutcomes()),
			declared:   int(ScheduledRunFailure) + 1,
			outOfRange: []string{ScheduledRunOutcome(-1).String(), (ScheduledRunFailure + 1).String()},
		},
		{
			name:       "Provider",
			labels:     telemetry.LabelValues(allProviders()),
			declared:   int(ProviderPlaid) + 1,
			outOfRange: []string{Provider(-1).String(), (ProviderPlaid + 1).String()},
		},
		{
			name:       "ProviderOperation",
			labels:     telemetry.LabelValues(allProviderOperations()),
			declared:   int(OperationRecurringTransactions) + 1,
			outOfRange: []string{ProviderOperation(-1).String(), (OperationRecurringTransactions + 1).String()},
		},
		{
			name:       "MCPTool",
			labels:     telemetry.LabelValues(AllMCPTools()),
			declared:   int(ToolSetSubscription) + 1,
			outOfRange: []string{MCPTool(-1).String(), (ToolSetSubscription + 1).String()},
		},
		{
			name:       "ConnectionStatus",
			labels:     telemetry.LabelValues(allConnectionStatuses()),
			declared:   int(ConnectionStatusOther) + 1,
			outOfRange: []string{ConnectionStatus(-1).String(), (ConnectionStatusOther + 1).String()},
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
