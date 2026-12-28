package httpkit

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

var errStarting = errors.New("still starting")

type Startup struct {
	pinger Pinger
	app    atomic.Pointer[http.Handler]
}

func NewStartup(pinger Pinger) *Startup {
	return &Startup{pinger: pinger}
}

func (s *Startup) Serve(app http.Handler) {
	s.app.Store(&app)
}

func (s *Startup) Ping(ctx context.Context) error {
	if s.app.Load() == nil {
		return errStarting
	}

	return s.pinger.Ping(ctx)
}

func (s *Startup) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	app := s.app.Load()
	if app == nil {
		w.Header().Set("Retry-After", "5")
		writeStatus(w, http.StatusServiceUnavailable, "starting")

		return
	}

	(*app).ServeHTTP(w, r)
}

type Serving struct {
	stop context.CancelFunc
	done chan struct{}
	err  error
}

func Start(ctx context.Context, stop context.CancelFunc, logger *slog.Logger, srv *http.Server, shutdownTimeout time.Duration) *Serving {
	serving := &Serving{stop: stop, done: make(chan struct{})}

	go func() {
		defer close(serving.done)

		serving.err = Run(ctx, logger, srv, shutdownTimeout)
		stop()
	}()

	return serving
}

func (s *Serving) Wait() error {
	<-s.done

	return s.err
}

func (s *Serving) Stop() error {
	s.stop()

	return s.Wait()
}
