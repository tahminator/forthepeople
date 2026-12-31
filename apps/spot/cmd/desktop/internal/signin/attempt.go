package signin

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type attempt struct {
	auth     *Auth
	state    string
	verifier string
	cancel   context.CancelFunc
}

func (c *attempt) receive(ctx context.Context, listener net.Listener) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", c.callback)

	server := &http.Server{Handler: mux, ReadHeaderTimeout: requestTimeout}

	stop := context.AfterFunc(ctx, func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()

		_ = server.Shutdown(shutdownCtx)
	})
	defer stop()

	_ = server.Serve(listener)

	reason := ErrorFailed
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		reason = ErrorExpired
	}

	c.auth.fail(c, reason)
}

func (c *attempt) callback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	if subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(c.state)) != 1 {
		http.Error(w, "This sign-in link is not from spot.", http.StatusBadRequest)

		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if reason := c.complete(r.Context(), query.Get("code"), query.Get("error")); reason != "" {
		c.auth.fail(c, reason)
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("Couldn't sign you in. Go back to spot to see why."))

		return
	}

	_, _ = w.Write([]byte("You're signed in. You can close this tab and go back to spot."))
}

func (c *attempt) complete(ctx context.Context, code, refused string) Error {
	if refused == string(ErrorNotAllowed) {
		return ErrorNotAllowed
	}

	if refused != "" || code == "" {
		return ErrorFailed
	}

	session, err := c.auth.exchange(ctx, code, c.verifier)
	if err != nil {
		slog.WarnContext(ctx, "finish signing in", "err", err)

		return ErrorFailed
	}

	if !c.auth.succeed(c, session) {
		return ErrorExpired
	}

	return ""
}
