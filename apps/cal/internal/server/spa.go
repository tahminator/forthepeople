package server

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

const (
	indexFile   = "index.html"
	embedFile   = "embed.html"
	mapFontsDir = "map-fonts/"
)

var noCacheFiles = map[string]bool{
	indexFile:              true,
	"sw.js":                true,
	"manifest.webmanifest": true,
}

type spa struct {
	files fs.FS
}

func NewSPA(dir string) http.Handler {
	return spa{files: os.DirFS(dir)}
}

func (s spa) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

	if !s.isFile(name) && strings.HasPrefix(name, mapFontsDir) {
		http.NotFound(w, r)

		return
	}

	if name == "" || name == embedFile || !s.isFile(name) {
		name = indexFile
	}

	setCacheHeaders(w, name)

	if name == indexFile {
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		w.Header().Set("X-Frame-Options", "DENY")
	}

	http.ServeFileFS(w, r, s.files, name)
}

func (s spa) isFile(name string) bool {
	info, err := fs.Stat(s.files, name)

	return err == nil && info.Mode().IsRegular()
}

func setCacheHeaders(w http.ResponseWriter, name string) {
	switch {
	case strings.HasPrefix(name, "assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case strings.HasPrefix(name, mapFontsDir):
		w.Header().Set("Cache-Control", "public, max-age=604800")
	case noCacheFiles[name]:
		w.Header().Set("Cache-Control", "no-cache")
	}
}

type embedPage struct {
	files          fs.FS
	frameAncestors string
}

func NewEmbedPage(dir string, allowedOrigins []string) http.Handler {
	if len(allowedOrigins) == 0 {
		return http.NotFoundHandler()
	}

	return embedPage{
		files:          os.DirFS(dir),
		frameAncestors: "frame-ancestors " + strings.Join(allowedOrigins, " "),
	}
}

func (e embedPage) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

		return
	}

	w.Header().Set("Content-Security-Policy", e.frameAncestors)
	w.Header().Set("Cache-Control", "no-store")

	http.ServeFileFS(w, r, e.files, embedFile)
}
