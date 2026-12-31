package signin

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
)

type attempt struct {
	auth     *Auth
	clientID string
	oauth    *spotify.OAuth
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

	err := server.Serve(listener)

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = errSignInExpired
	}

	c.auth.fail(c, err)
}

func (c *attempt) callback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	if subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(c.state)) != 1 {
		http.Error(w, "This sign-in link is not from spot.", http.StatusBadRequest)

		return
	}

	err := c.complete(query.Get("code"), query.Get("error"))

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if err != nil {
		c.auth.fail(c, err)
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("Couldn't connect Spotify. Go back to spot to see why."))

		return
	}

	_, _ = w.Write([]byte("Spotify is connected. You can close this tab and go back to spot."))
}

func (c *attempt) complete(code, denied string) error {
	if denied != "" {
		return fmt.Errorf("%w: %s", errRefused, denied)
	}

	tokens, err := c.oauth.Exchange(c.auth.ctx, code, oauth2.VerifierOption(c.verifier))
	if err != nil {
		return fmt.Errorf("finish signing in: %w", err)
	}

	profile, err := c.auth.api.Profile(c.auth.ctx, tokens.Access)
	if err != nil {
		return err
	}

	return c.auth.succeed(c, tokens, profile)
}
