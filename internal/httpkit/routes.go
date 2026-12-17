package httpkit

import "net/http"

func RegisterFallbacks(mux *http.ServeMux, spa http.Handler) {
	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/oauth/", http.NotFoundHandler())
	mux.Handle("/.well-known/", http.NotFoundHandler())

	if spa != nil {
		mux.Handle("/", spa)
	}
}

func MethodNotAllowed(allow string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})
}
