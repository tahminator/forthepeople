package httpkit

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutesMCPAndOAuthPathsNeverFallThroughToTheSPA(t *testing.T) {
	mux := http.NewServeMux()
	spa := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html>app</html>"))
	})

	RegisterFallbacks(mux, spa)

	for _, path := range []string{"/oauth/unknown", "/.well-known/unknown", "/oauth/token", "/api/unknown"} {
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

		if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "<html") {
			t.Errorf("%s: status %d body %q, want 404 without the SPA", path, rec.Code, rec.Body.String())
		}
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/settings", nil))

	if !strings.Contains(rec.Body.String(), "<html") {
		t.Errorf("/settings body %q, want the SPA", rec.Body.String())
	}
}
