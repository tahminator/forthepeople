package httpkit

import (
	"net/http"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

func WithOps(app http.Handler, health *HealthHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", health.Live)
	mux.HandleFunc("GET /readyz", health.Ready)
	mux.Handle("GET /metrics", telemetry.Handler())
	mux.Handle("/", app)

	return mux
}
