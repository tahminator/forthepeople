package metrics

import "testing"

func TestEnumLabels(t *testing.T) {
	tests := []struct {
		name       string
		labels     []string
		declared   int
		outOfRange []string
	}{
		{
			name:       "LoginOutcome",
			labels:     labelValues(allLoginOutcomes()),
			declared:   int(LoginError) + 1,
			outOfRange: []string{LoginOutcome(-1).String(), (LoginError + 1).String()},
		},
		{
			name:       "CallOutcome",
			labels:     labelValues(allCallOutcomes()),
			declared:   int(CallError) + 1,
			outOfRange: []string{CallOutcome(-1).String(), (CallError + 1).String()},
		},
		{
			name:       "RouteGroup",
			labels:     labelValues(allRouteGroups()),
			declared:   int(RouteGroupStatic) + 1,
			outOfRange: []string{RouteGroup(-1).String(), (RouteGroupStatic + 1).String()},
		},
		{
			name:       "PushOutcome",
			labels:     labelValues(allPushOutcomes()),
			declared:   int(PushOutcomeError) + 1,
			outOfRange: []string{PushOutcome(-1).String(), (PushOutcomeError + 1).String()},
		},
		{
			name:       "Method",
			labels:     labelValues(allMethods()),
			declared:   int(MethodOther) + 1,
			outOfRange: []string{Method(-1).String(), (MethodOther + 1).String()},
		},
		{
			name:       "StatusClass",
			labels:     labelValues(allStatusClasses()),
			declared:   int(StatusClass5xx) + 1,
			outOfRange: []string{StatusClass(-1).String(), (StatusClass5xx + 1).String()},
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
