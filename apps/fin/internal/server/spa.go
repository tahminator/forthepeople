package server

import (
	"net/http"

	"github.com/tahminator/forthepeople/internal/httpkit"
)

var mapFonts = httpkit.StaticDir{Prefix: "map-fonts/", CacheControl: "public, max-age=604800"}

func NewSPA(dir string) http.Handler {
	return httpkit.NewSPA(dir, httpkit.SPAOptions{StaticDirs: []httpkit.StaticDir{mapFonts}})
}
