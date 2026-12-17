package server

import (
	"strings"

	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

var standardRouteGroupOf = httpkit.RouteGrouper("/accounts/")

func RouteGroupOf(path string) telemetry.RouteGroup {
	if path == "/api/embeds" || path == "/api/embed/event" || strings.HasPrefix(path, "/api/embed/") || path == "/embed" || strings.HasPrefix(path, "/embed/") {
		return metrics.RouteGroupEmbed
	}

	return standardRouteGroupOf(path)
}
