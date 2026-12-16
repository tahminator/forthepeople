package handler

import (
	"html"
	"io"
	"net/http"
	"net/url"
)

func forwardCallback(w http.ResponseWriter, r *http.Request, finishPath, title, message string) {
	query := r.URL.Query()
	forward := url.Values{}

	for _, key := range []string{"code", "state", "error"} {
		if value := query.Get(key); value != "" {
			forward.Set(key, value)
		}
	}

	next := html.EscapeString(finishPath + "?" + forward.Encode())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(http.StatusOK)

	_, _ = io.WriteString(w, `<!doctype html><meta charset="utf-8"><meta http-equiv="refresh" content="0;url=`+next+`">`+
		`<title>`+title+`</title><p>`+message+` <a href="`+next+`">Continue</a></p>`)
}
