package httpkit

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestStartupAnswersProbesBeforeTheAppIsReady(t *testing.T) {
	startup := NewStartup(fakePinger{})
	app := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	router := WithOps(startup, NewHealthHandler(startup))

	before := map[string]int{"/healthz": http.StatusOK, "/readyz": http.StatusServiceUnavailable, "/api/me": http.StatusServiceUnavailable}
	for path, want := range before {
		if got := serveOps(t, router, http.MethodGet, path).Code; got != want {
			t.Errorf("before the key: %s = %d, want %d", path, got, want)
		}
	}

	startup.Serve(app)

	after := map[string]int{"/healthz": http.StatusOK, "/readyz": http.StatusOK, "/api/me": http.StatusTeapot}
	for path, want := range after {
		if got := serveOps(t, router, http.MethodGet, path).Code; got != want {
			t.Errorf("after the key: %s = %d, want %d", path, got, want)
		}
	}
}

func TestStartStopsTheAppWhenTheListenerFails(t *testing.T) {
	taken, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	t.Cleanup(func() { _ = taken.Close() })

	ctx, stop := context.WithCancel(t.Context())
	srv := &http.Server{Addr: taken.Addr().String(), Handler: http.NotFoundHandler(), ReadHeaderTimeout: time.Second}

	serving := Start(ctx, stop, slog.New(slog.DiscardHandler), srv, time.Second)

	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("a listener that can't start left the app waiting")
	}

	if err := serving.Stop(); err == nil || errors.Is(err, context.Canceled) {
		t.Errorf("Stop = %v, want the listen error", err)
	}
}
