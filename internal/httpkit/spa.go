package httpkit

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
)

const (
	indexFile    = "index.html"
	assetsPrefix = "assets/"
)

var noCacheFiles = map[string]bool{
	indexFile:              true,
	"sw.js":                true,
	"manifest.webmanifest": true,
}

type StaticDir struct {
	Prefix       string
	CacheControl string
}

type SPAOptions struct {
	Hidden     []string
	StaticDirs []StaticDir
}

type spa struct {
	files   fs.FS
	options SPAOptions
}

func NewSPA(dir string, options SPAOptions) http.Handler {
	return NewSPAFromFS(os.DirFS(dir), options)
}

func NewSPAFromFS(files fs.FS, options SPAOptions) http.Handler {
	return spa{files: files, options: options}
}

func (s spa) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	static, isStatic := s.staticDir(name)

	isAsset := strings.HasPrefix(name, assetsPrefix)

	if (isStatic || isAsset) && !s.isFile(name) {
		http.NotFound(w, r)

		return
	}

	if name == "" || slices.Contains(s.options.Hidden, name) || !s.isFile(name) {
		name = indexFile
	}

	switch {
	case isStatic:
		w.Header().Set("Cache-Control", static.CacheControl)
	case isAsset:
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case noCacheFiles[name]:
		w.Header().Set("Cache-Control", "no-cache")
	}

	if name == indexFile {
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		w.Header().Set("X-Frame-Options", "DENY")
	}

	http.ServeFileFS(w, r, s.files, name)
}

func (s spa) staticDir(name string) (StaticDir, bool) {
	for _, dir := range s.options.StaticDirs {
		if strings.HasPrefix(name, dir.Prefix) {
			return dir, true
		}
	}

	return StaticDir{}, false
}

func (s spa) isFile(name string) bool {
	info, err := fs.Stat(s.files, name)

	return err == nil && info.Mode().IsRegular()
}
