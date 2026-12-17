package server

import (
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/tahminator/forthepeople/internal/httpkit"
)

const EmbedFile = "embed.html"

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

	http.ServeFileFS(w, r, e.files, EmbedFile)
}

func NewSPA(dir string) http.Handler {
	return httpkit.NewSPA(dir, httpkit.SPAOptions{Hidden: []string{EmbedFile}})
}
