package server

import (
	"testing"

	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

func TestRouteGroupOf(t *testing.T) {
	tests := []struct {
		path  string
		group telemetry.RouteGroup
	}{
		{path: "/api/x", group: telemetry.RouteGroupAPI},
		{path: "/api/embeds", group: metrics.RouteGroupEmbed},
		{path: "/api/embed/event", group: metrics.RouteGroupEmbed},
		{path: "/api/embed/event/rsvp", group: metrics.RouteGroupEmbed},
		{path: "/embed/event", group: metrics.RouteGroupEmbed},
		{path: "/auth/google/login", group: telemetry.RouteGroupAuth},
		{path: "/accounts/google/start", group: telemetry.RouteGroupAuth},
		{path: "/accounts/google/callback", group: telemetry.RouteGroupAuth},
		{path: "/", group: telemetry.RouteGroupStatic},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			if got := RouteGroupOf(tc.path); got != tc.group {
				t.Errorf("RouteGroupOf(%q) = %s, want %s", tc.path, got, tc.group)
			}
		})
	}
}
