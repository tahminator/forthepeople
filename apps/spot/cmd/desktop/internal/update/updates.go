package update

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const checkTimeout = 30 * time.Second

type Status string

const (
	StatusUnsupported   Status = "unsupported"
	StatusIdle          Status = "idle"
	StatusUpToDate      Status = "up_to_date"
	StatusAvailable     Status = "available"
	StatusInstalling    Status = "installing"
	StatusInstallFailed Status = "install_failed"
)

type State struct {
	Status  Status
	Version string
}

type Source interface {
	Check(ctx context.Context) (version string, err error)
	Install(ctx context.Context) error
}

type Updates struct {
	ctx    context.Context
	source Source

	mu    sync.Mutex
	state State
}

func New(ctx context.Context, source Source, supported bool) *Updates {
	status := StatusUnsupported
	if supported {
		status = StatusIdle
	}

	return &Updates{ctx: ctx, source: source, state: State{Status: status}}
}

func (u *Updates) State() State {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.state
}

func (u *Updates) Check() (State, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.state.Status == StatusUnsupported || u.state.Status == StatusInstalling {
		return u.state, nil
	}

	ctx, cancel := context.WithTimeout(u.ctx, checkTimeout)
	defer cancel()

	version, err := u.source.Check(ctx)
	if err != nil {
		return State{}, err
	}

	u.state = State{Status: StatusUpToDate}
	if version != "" {
		u.state = State{Status: StatusAvailable, Version: version}
	}

	return u.state, nil
}

func (u *Updates) Install() {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.state.Status != StatusAvailable && u.state.Status != StatusInstallFailed {
		return
	}

	u.state.Status = StatusInstalling

	go u.install()
}

func (u *Updates) install() {
	err := u.source.Install(u.ctx)
	if err == nil {
		return
	}

	slog.WarnContext(u.ctx, "install the update", "err", err)

	u.mu.Lock()
	defer u.mu.Unlock()

	u.state.Status = StatusInstallFailed
}
