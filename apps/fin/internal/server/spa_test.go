package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/tahminator/forthepeople/apps/fin/internal/server"
)

const glyphBody = "glyphs"

func newGlyphDist(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	files := map[string]string{
		"index.html":                        "<!doctype html>",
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

func TestSPAMapGlyphsAreCachedForAWeek(t *testing.T) {
	rec := httptest.NewRecorder()

	server.NewSPA(newGlyphDist(t)).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/map-fonts/Inter-Regular/0-255.pbf", nil))

	if rec.Code != http.StatusOK || rec.Body.String() != glyphBody {
		t.Fatalf("status = %d, body = %q, want 200 with the glyphs", rec.Code, rec.Body.String())
	}

	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=604800" {
		t.Errorf("Cache-Control = %q, want a week", got)
	}
}

func TestSPAMissingMapGlyphsAreNotFound(t *testing.T) {
	rec := httptest.NewRecorder()

	server.NewSPA(newGlyphDist(t)).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/map-fonts/Inter-Regular/1536-1791.pbf", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	if rec.Body.String() == "<!doctype html>" {
		t.Error("served index for a missing glyph range")
	}
}
