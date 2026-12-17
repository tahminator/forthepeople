package telemetry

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
			labels:     LabelValues(allLoginOutcomes()),
			declared:   int(LoginError) + 1,
			outOfRange: []string{LoginOutcome(-1).String(), (LoginError + 1).String()},
		},
		{
			name:       "CallOutcome",
			labels:     LabelValues(AllCallOutcomes()),
			declared:   int(CallError) + 1,
			outOfRange: []string{CallOutcome(-1).String(), (CallError + 1).String()},
		},
		{
			name:       "OAuthGrantType",
			labels:     LabelValues(allOAuthGrantTypes()),
			declared:   int(OAuthGrantRefreshToken) + 1,
			outOfRange: []string{OAuthGrantType(-1).String(), (OAuthGrantRefreshToken + 1).String()},
		},
		{
			name:       "OAuthOutcome",
			labels:     LabelValues(allOAuthOutcomes()),
			declared:   int(OAuthOutcomeError) + 1,
			outOfRange: []string{OAuthOutcome(-1).String(), (OAuthOutcomeError + 1).String()},
		},
		{
			name:       "ClientSource",
			labels:     LabelValues(allClientSources()),
			declared:   int(ClientSourceRegistered) + 1,
			outOfRange: []string{ClientSource(-1).String(), (ClientSourceRegistered + 1).String()},
		},
		{
			name:       "ConsentDecision",
			labels:     LabelValues(allConsentDecisions()),
			declared:   int(ConsentDenied) + 1,
			outOfRange: []string{ConsentDecision(-1).String(), (ConsentDenied + 1).String()},
		},
		{
			name:       "ToolOutcome",
			labels:     LabelValues(AllToolOutcomes()),
			declared:   int(ToolOutcomeError) + 1,
			outOfRange: []string{ToolOutcome(-1).String(), (ToolOutcomeError + 1).String()},
		},
		{
			name:       "PushOutcome",
			labels:     LabelValues(allPushOutcomes()),
			declared:   int(PushOutcomeError) + 1,
			outOfRange: []string{PushOutcome(-1).String(), (PushOutcomeError + 1).String()},
		},
		{
			name:       "Method",
			labels:     LabelValues(allMethods()),
			declared:   int(MethodOther) + 1,
			outOfRange: []string{Method(-1).String(), (MethodOther + 1).String()},
		},
		{
			name:       "StatusClass",
			labels:     LabelValues(allStatusClasses()),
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

func TestStandardRouteGroupsAreDistinct(t *testing.T) {
	seen := map[string]bool{}

	for _, label := range LabelValues(StandardRouteGroups()) {
		if seen[label] || label == "" {
			t.Fatalf("route group %q is empty or repeated", label)
		}

		seen[label] = true
	}

	if len(seen) != 6 {
		t.Fatalf("got %d standard route groups, want 6", len(seen))
	}
}
