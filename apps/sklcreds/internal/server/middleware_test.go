package server_test

import (
	"testing"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/server"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

func TestRouteGroupOf(t *testing.T) {
	tests := []struct {
		path  string
		group telemetry.RouteGroup
	}{
		{path: "/api/credentials", group: telemetry.RouteGroupAPI},
		{path: "/auth/google/login", group: telemetry.RouteGroupAuth},
		{path: "/mcp", group: telemetry.RouteGroupMCP},
		{path: "/.well-known/oauth-protected-resource/mcp", group: telemetry.RouteGroupOAuth},
		{path: "/", group: telemetry.RouteGroupStatic},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			if got := server.RouteGroupOf(tc.path); got != tc.group {
				t.Errorf("RouteGroupOf(%q) = %s, want %s", tc.path, got, tc.group)
			}
		})
	}
}
