package handler

import (
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const callbackStyle = `:root{color-scheme:light dark;background:#f2f2f7;color:#000}` +
	`@media (prefers-color-scheme:dark){:root{background:#000;color:#fff}}` +
	`body{margin:0;min-height:100dvh;display:grid;place-items:center;font:17px -apple-system,BlinkMacSystemFont,system-ui,sans-serif}` +
	`main{text-align:center}p{margin:0 0 12px;opacity:.6}` +
	`a{color:#007aff;text-decoration:none;opacity:0;animation:reveal 0s 4s forwards}` +
	`@keyframes reveal{to{opacity:1}}`

func forwardCallback(w http.ResponseWriter, r *http.Request, path string) {
	query := r.URL.Query()
	forward := url.Values{}

	for _, key := range []string{"code", "state", "error"} {
		if value := query.Get(key); value != "" {
			forward.Set(key, value)
		}
	}

	next := path + "?" + forward.Encode()
	href := html.EscapeString(next)
	script := strings.ReplaceAll(strconv.Quote(next), "<", `\u003c`)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	w.WriteHeader(http.StatusOK)

	_, _ = io.WriteString(w, `<!doctype html><html lang="en"><meta charset="utf-8">`+
		`<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">`+
		`<meta name="color-scheme" content="light dark">`+
		`<title>Connecting Spotify</title><style>`+callbackStyle+`</style>`+
		`<script>location.replace(`+script+`)</script>`+
		`<noscript><meta http-equiv="refresh" content="0;url=`+href+`"></noscript>`+
		`<main><p>Connecting Spotify…</p><a href="`+href+`">Continue</a></main></html>`)
}
