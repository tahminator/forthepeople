package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/tahminator/forthepeople/apps/cal/internal/server"
)

const (
	indexBody = "<!doctype html><title>cal</title>"
	embedBody = "<!doctype html><title>cal embed</title>"
	assetBody = "console.log('cal')"
	swBody    = "self.addEventListener('fetch', () => {})"
	glyphBody = "glyphs"
	immutable = "public, max-age=31536000, immutable"
)

func newDist(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	files := map[string]string{
		"index.html":                        indexBody,
		"embed.html":                        embedBody,
		"assets/app-123.js":                 assetBody,
		"sw.js":                             swBody,
		"map-fonts/Inter-Regular/0-255.pbf": glyphBody,
	}

	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))

		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}

		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	return dir
}

func TestSPA(t *testing.T) {
	spa := server.NewSPA(newDist(t))

	tests := []struct {
		name         string
		path         string
		body         string
		cacheControl string
	}{
		{name: "hashed asset is immutable", path: "/assets/app-123.js", body: assetBody, cacheControl: immutable},
		{name: "root serves index without caching", path: "/", body: indexBody, cacheControl: "no-cache"},
		{name: "client route falls back to index", path: "/transactions", body: indexBody, cacheControl: "no-cache"},
		{name: "nested client route falls back to index", path: "/connections/abc/settings", body: indexBody, cacheControl: "no-cache"},
		{name: "missing asset falls back to index", path: "/assets/missing.js", body: indexBody, cacheControl: "no-cache"},
		{name: "directory falls back to index", path: "/assets", body: indexBody, cacheControl: "no-cache"},
		{name: "direct embed.html falls back to index", path: "/embed.html", body: indexBody, cacheControl: "no-cache"},
		{name: "service worker is never cached", path: "/sw.js", body: swBody, cacheControl: "no-cache"},
		{name: "map glyphs are cached for a week", path: "/map-fonts/Inter-Regular/0-255.pbf", body: glyphBody, cacheControl: "public, max-age=604800"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			spa.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}

			if rec.Body.String() != tc.body {
				t.Errorf("body = %q, want %q", rec.Body.String(), tc.body)
			}

			if got := rec.Header().Get("Cache-Control"); got != tc.cacheControl {
				t.Errorf("Cache-Control = %q, want %q", got, tc.cacheControl)
			}

			if tc.body == indexBody {
				if got := rec.Header().Get("Content-Security-Policy"); got != "frame-ancestors 'none'" {
					t.Errorf("CSP = %q, want frame-ancestors 'none'", got)
				}

				if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
					t.Errorf("X-Frame-Options = %q, want DENY", got)
				}
			}
		})
	}
}

func TestEmbedPage(t *testing.T) {
	dir := newDist(t)
	page := server.NewEmbedPage(dir, []string{"https://eml.example.com", "https://eml2.example.com"})

	rec := httptest.NewRecorder()
	page.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/embed/event", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != embedBody {
		t.Errorf("body = %q, want %q", rec.Body.String(), embedBody)
	}

	if got := rec.Header().Get("Content-Security-Policy"); got != "frame-ancestors https://eml.example.com https://eml2.example.com" {
		t.Errorf("CSP = %q, want frame-ancestors origins", got)
	}

	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	disabled := server.NewEmbedPage(dir, nil)
	recDisabled := httptest.NewRecorder()
	disabled.ServeHTTP(recDisabled, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/embed/event", nil))

	if recDisabled.Code != http.StatusNotFound {
		t.Errorf("disabled status = %d, want %d", recDisabled.Code, http.StatusNotFound)
	}
}

func TestSPARejectsNonReadMethods(t *testing.T) {
	spa := server.NewSPA(newDist(t))

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			rec := httptest.NewRecorder()

			spa.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, "/transactions", nil))

			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
			}

			if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
				t.Errorf("Allow = %q, want %q", got, "GET, HEAD")
			}

			if rec.Body.String() == indexBody {
				t.Error("served index for a non-read method")
			}
		})
	}
}

func TestSPAHeadServesHeadersWithoutBody(t *testing.T) {
	spa := server.NewSPA(newDist(t))
	rec := httptest.NewRecorder()

	spa.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodHead, "/assets/app-123.js", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}

	if got := rec.Header().Get("Cache-Control"); got != immutable {
		t.Errorf("Cache-Control = %q, want %q", got, immutable)
	}
}

func TestSPAMissingMapGlyphsAreNotFound(t *testing.T) {
	spa := server.NewSPA(newDist(t))
	rec := httptest.NewRecorder()

	spa.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/map-fonts/Inter-Regular/1536-1791.pbf", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	if rec.Body.String() == indexBody {
		t.Error("served index for a missing glyph range")
	}
}
