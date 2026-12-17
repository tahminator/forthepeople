package httpkit

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/internal/telemetry"
)

type servedRequest struct {
	group  telemetry.RouteGroup
	method telemetry.Method
	status int
}

type observeRequestRecorder struct {
	telemetry.Noop
	served []servedRequest
}

func (r *observeRequestRecorder) HTTPRequestServed(group telemetry.RouteGroup, method telemetry.Method, status int, _ time.Duration) {
	r.served = append(r.served, servedRequest{group: group, method: method, status: status})
}

type routeRecorder struct {
	telemetry.Noop
	routes []telemetry.Route
}

func (r *routeRecorder) RouteServed(route telemetry.Route, _ int, _ time.Duration) {
	r.routes = append(r.routes, route)
}

func TestObserveRecordsMatchedRoutePattern(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/accounts/{id}", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("/assets/", func(http.ResponseWriter, *http.Request) {})

	tests := []struct {
		method string
		path   string
		want   telemetry.Route
	}{
		{method: http.MethodGet, path: "/api/accounts/42", want: "GET /api/accounts/{id}"},
		{method: http.MethodGet, path: "/assets/app.js", want: "/assets/"},
		{method: http.MethodPost, path: "/api/accounts/42", want: telemetry.RouteUnmatched},
		{method: http.MethodGet, path: "/unknown", want: telemetry.RouteUnmatched},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			recorder := &routeRecorder{}
			observed := Observe(mux, recorder, slog.New(slog.DiscardHandler), func(path string) telemetry.RouteGroup {
				return RouteGrouper()(path)
			})

			observed.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, nil))

			if len(recorder.routes) != 1 || recorder.routes[0] != tc.want {
				t.Errorf("routes = %q, want [%q]", recorder.routes, tc.want)
			}
		})
	}
}

func TestObserveRecordsStatus(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		handler http.HandlerFunc
		want    servedRequest
	}{
		{
			name:   "explicit not found",
			method: http.MethodGet,
			path:   "/api/unknown",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			want: servedRequest{group: telemetry.RouteGroupAPI, method: telemetry.MethodGet, status: http.StatusNotFound},
		},
		{
			name:   "body without header is ok",
			method: http.MethodGet,
			path:   "/assets/app.js",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("ok"))
			},
			want: servedRequest{group: telemetry.RouteGroupStatic, method: telemetry.MethodGet, status: http.StatusOK},
		},
		{
			name:   "first header wins",
			method: http.MethodPost,
			path:   "/auth/logout",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusSeeOther)
				w.WriteHeader(http.StatusInternalServerError)
			},
			want: servedRequest{group: telemetry.RouteGroupAuth, method: telemetry.MethodPost, status: http.StatusSeeOther},
		},
		{
			name:   "header after body is ignored",
			method: http.MethodDelete,
			path:   "/api/connections/1",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("done"))
				w.WriteHeader(http.StatusInternalServerError)
			},
			want: servedRequest{group: telemetry.RouteGroupAPI, method: telemetry.MethodDelete, status: http.StatusOK},
		},
		{
			name:   "unusual method is other",
			method: http.MethodOptions,
			path:   "/openapi.json",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			},
			want: servedRequest{group: telemetry.RouteGroupDocs, method: telemetry.MethodOther, status: http.StatusNoContent},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &observeRequestRecorder{}
			observed := Observe(tc.handler, recorder, slog.New(slog.DiscardHandler), func(path string) telemetry.RouteGroup {
				return RouteGrouper()(path)
			})
			rec := httptest.NewRecorder()

			observed.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, nil))

			if len(recorder.served) != 1 {
				t.Fatalf("served = %+v, want exactly one record", recorder.served)
			}

			if recorder.served[0] != tc.want {
				t.Errorf("served = %+v, want %+v", recorder.served[0], tc.want)
			}
		})
	}
}
