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
			declared:   int(RouteGroupEmbed) + 1,
			outOfRange: []string{RouteGroup(-1).String(), (RouteGroupEmbed + 1).String()},
		},
		{
			name:       "OAuthGrantType",
			labels:     labelValues(allOAuthGrantTypes()),
			declared:   int(OAuthGrantRefreshToken) + 1,
			outOfRange: []string{OAuthGrantType(-1).String(), (OAuthGrantRefreshToken + 1).String()},
		},
		{
			name:       "OAuthOutcome",
			labels:     labelValues(allOAuthOutcomes()),
			declared:   int(OAuthOutcomeError) + 1,
			outOfRange: []string{OAuthOutcome(-1).String(), (OAuthOutcomeError + 1).String()},
		},
		{
			name:       "ClientSource",
			labels:     labelValues(allClientSources()),
			declared:   int(ClientSourceRegistered) + 1,
			outOfRange: []string{ClientSource(-1).String(), (ClientSourceRegistered + 1).String()},
		},
		{
			name:       "ConsentDecision",
			labels:     labelValues(allConsentDecisions()),
			declared:   int(ConsentDenied) + 1,
			outOfRange: []string{ConsentDecision(-1).String(), (ConsentDenied + 1).String()},
		},
		{
			name:       "MCPTool",
			labels:     labelValues(AllMCPTools()),
			declared:   int(ToolRespondToEvent) + 1,
			outOfRange: []string{MCPTool(-1).String(), (ToolRespondToEvent + 1).String()},
		},
		{
			name:       "ToolOutcome",
			labels:     labelValues(allToolOutcomes()),
			declared:   int(ToolOutcomeError) + 1,
			outOfRange: []string{ToolOutcome(-1).String(), (ToolOutcomeError + 1).String()},
		},
		{
			name:       "PushOutcome",
			labels:     labelValues(allPushOutcomes()),
			declared:   int(PushOutcomeError) + 1,
			outOfRange: []string{PushOutcome(-1).String(), (PushOutcomeError + 1).String()},
		},
		{
			name:       "EventWriteOperation",
			labels:     labelValues(allEventWriteOperations()),
			declared:   int(EventWriteRespond) + 1,
			outOfRange: []string{EventWriteOperation(-1).String(), (EventWriteRespond + 1).String()},
		},
		{
			name:       "EventWriteOutcome",
			labels:     labelValues(allEventWriteOutcomes()),
			declared:   int(EventWriteOutcomeError) + 1,
			outOfRange: []string{EventWriteOutcome(-1).String(), (EventWriteOutcomeError + 1).String()},
		},
		{
			name:       "Method",
			labels:     labelValues(allMethods()),
			declared:   int(MethodOther) + 1,
			outOfRange: []string{Method(-1).String(), (MethodOther + 1).String()},
		},
		{
			name:       "SyncTrigger",
			labels:     labelValues(allSyncTriggers()),
			declared:   int(SyncTriggerScheduled) + 1,
			outOfRange: []string{SyncTrigger(-1).String(), (SyncTriggerScheduled + 1).String()},
		},
		{
			name:       "SyncOutcome",
			labels:     labelValues(allSyncOutcomes()),
			declared:   int(SyncSkipped) + 1,
			outOfRange: []string{SyncOutcome(-1).String(), (SyncSkipped + 1).String()},
		},
		{
			name:       "ProviderOperation",
			labels:     labelValues(allProviderOperations()),
			declared:   int(ProviderOperationFind) + 1,
			outOfRange: []string{ProviderOperation(-1).String(), (ProviderOperationFind + 1).String()},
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
