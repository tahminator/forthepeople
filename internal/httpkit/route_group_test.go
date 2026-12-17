package httpkit

import (
	"testing"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

func TestRouteGrouper(t *testing.T) {
	tests := []struct {
		path  string
		group telemetry.RouteGroup
	}{
		{path: "/api", group: telemetry.RouteGroupAPI},
		{path: "/api/x", group: telemetry.RouteGroupAPI},
		{path: "/api/items/123/sync", group: telemetry.RouteGroupAPI},
		{path: "/version", group: telemetry.RouteGroupAPI},
		{path: "/versions", group: telemetry.RouteGroupStatic},
		{path: "/apiary", group: telemetry.RouteGroupStatic},
		{path: "/auth/google/login", group: telemetry.RouteGroupAuth},
		{path: "/auth/google/callback", group: telemetry.RouteGroupAuth},
		{path: "/linked/google/start", group: telemetry.RouteGroupAuth},
		{path: "/linkedx", group: telemetry.RouteGroupStatic},
		{path: "/openapi.json", group: telemetry.RouteGroupDocs},
		{path: "/openapi.yaml", group: telemetry.RouteGroupDocs},
		{path: "/swagger", group: telemetry.RouteGroupDocs},
		{path: "/swagger/index.html", group: telemetry.RouteGroupDocs},
		{path: "/swaggerish", group: telemetry.RouteGroupStatic},
		{path: "/", group: telemetry.RouteGroupStatic},
		{path: "/mcp", group: telemetry.RouteGroupMCP},
		{path: "/mcpx", group: telemetry.RouteGroupStatic},
		{path: "/oauth/token", group: telemetry.RouteGroupOAuth},
		{path: "/.well-known/oauth-authorization-server", group: telemetry.RouteGroupOAuth},
		{path: "/assets/x", group: telemetry.RouteGroupStatic},
		{path: "/settings", group: telemetry.RouteGroupStatic},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			if got := RouteGrouper("/linked/")(tc.path); got != tc.group {
				t.Errorf("RouteGrouper(%q) = %s, want %s", tc.path, got, tc.group)
			}
		})
	}
}
