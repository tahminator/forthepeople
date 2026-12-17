package httpkit

import (
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

func Observe(next http.Handler, recorder telemetry.Recorder, logger *slog.Logger, routeGroupOf func(path string) telemetry.RouteGroup) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		writer := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(writer, r)

		elapsed := time.Since(started)

		route := telemetry.RouteOf(r.Pattern)

		recorder.HTTPRequestServed(routeGroupOf(r.URL.Path), telemetry.MethodOf(r.Method), writer.status, elapsed)
		recorder.RouteServed(route, writer.status, elapsed)
		logger.InfoContext(
			r.Context(),
			"request",
			"method", r.Method,
			"path", r.URL.Path,
			"route", route.String(),
			"status", writer.status,
			"duration_ms", elapsed.Milliseconds(),
		)
	})
}

func RouteGrouper(authPrefixes ...string) func(path string) telemetry.RouteGroup {
	return func(path string) telemetry.RouteGroup {
		switch {
		case path == "/api" || strings.HasPrefix(path, "/api/") || path == "/version":
			return telemetry.RouteGroupAPI
		case strings.HasPrefix(path, "/auth/") || slices.ContainsFunc(authPrefixes, func(prefix string) bool { return strings.HasPrefix(path, prefix) }):
			return telemetry.RouteGroupAuth
		case path == "/mcp":
			return telemetry.RouteGroupMCP
		case strings.HasPrefix(path, "/oauth/") || strings.HasPrefix(path, "/.well-known/"):
			return telemetry.RouteGroupOAuth
		case strings.HasPrefix(path, "/openapi") || path == "/swagger" || strings.HasPrefix(path, "/swagger/"):
			return telemetry.RouteGroupDocs
		}

		return telemetry.RouteGroupStatic
	}
}

type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(status int) {
	if !w.wroteHeader {
		w.status = status
		w.wroteHeader = true
	}

	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(body []byte) (int, error) {
	w.wroteHeader = true

	return w.ResponseWriter.Write(body)
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
