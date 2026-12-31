package signin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	loginPath       = "/auth/google/login"
	sessionPath     = "/api/auth/desktop-session"
	callbackAddress = "127.0.0.1:0"
	signInTimeout   = 10 * time.Minute
	requestTimeout  = 15 * time.Second
	maxResponseSize = 4 << 10
)

var errNoSession = errors.New("spot's server sent no session")

type Status string

const (
	StatusSignedOut Status = "signed_out"
	StatusWaiting   Status = "waiting"
	StatusSignedIn  Status = "signed_in"
)

type Error string

const (
	ErrorNotAllowed Error = "not_allowed"
	ErrorFailed     Error = "failed"
	ErrorExpired    Error = "expired"
)

type SessionStore interface {
	Load() (secret.String, error)
	Save(session secret.String) error
	Delete() error
}

type Options struct {
	ServerURL string
	OpenURL   func(string) error
	Sessions  SessionStore
}

type State struct {
	Status Status
	Error  Error
}

type Auth struct {
	Options

	ctx    context.Context
	client *http.Client

	mu      sync.Mutex
	state   State
	session secret.String
	attempt *attempt
}

type exchangeRequest struct {
	Code     string `json:"code"`
	Verifier string `json:"verifier"`
}

type exchangeResponse struct {
	Session string `json:"session"`
}

func New(ctx context.Context, options Options) *Auth {
	auth := &Auth{
		Options: options,
		ctx:     ctx,
		client:  &http.Client{Timeout: requestTimeout},
		state:   State{Status: StatusSignedOut},
	}

	saved, err := options.Sessions.Load()
	if err != nil {
		slog.WarnContext(ctx, "saved sign-in unavailable", "err", err)
	}

	if !saved.IsEmpty() {
		auth.session = saved
		auth.state.Status = StatusSignedIn
	}

	return auth
}

func (a *Auth) State() State {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.state
}

func (a *Auth) Session() secret.String {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.session
}

func (a *Auth) SignIn() error {
	var config net.ListenConfig

	listener, err := config.Listen(a.ctx, "tcp", callbackAddress)
	if err != nil {
		return fmt.Errorf("listen for the sign-in: %w", err)
	}

	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		_ = listener.Close()

		return fmt.Errorf("read the sign-in port: %w", err)
	}

	ctx, cancel := context.WithTimeout(a.ctx, signInTimeout)
	current := &attempt{auth: a, state: oauth2.GenerateVerifier(), verifier: oauth2.GenerateVerifier(), cancel: cancel}

	a.mu.Lock()
	a.stopAttempt()
	a.attempt = current
	a.state = State{Status: StatusWaiting}
	a.mu.Unlock()

	go current.receive(ctx, listener)

	query := url.Values{
		"desktop_port":      {port},
		"desktop_challenge": {oauth2.S256ChallengeFromVerifier(current.verifier)},
		"desktop_state":     {current.state},
	}

	if err := a.OpenURL(a.ServerURL + loginPath + "?" + query.Encode()); err != nil {
		a.fail(current, ErrorFailed)

		return fmt.Errorf("open your browser: %w", err)
	}

	return nil
}

func (a *Auth) Cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.attempt != nil {
		a.stopAttempt()
		a.state = a.settled("")
	}
}

func (a *Auth) Forget(used secret.String) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.session != used {
		return
	}

	a.session = secret.String{}

	if a.attempt == nil {
		a.state = State{Status: StatusSignedOut}
	}

	if err := a.Sessions.Delete(); err != nil {
		slog.WarnContext(a.ctx, "saved sign-in not removed", "err", err)
	}
}

func (a *Auth) exchange(ctx context.Context, code, verifier string) (secret.String, error) {
	body, err := json.Marshal(exchangeRequest{Code: code, Verifier: verifier})
	if err != nil {
		return secret.String{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, a.ServerURL+sessionPath, bytes.NewReader(body))
	if err != nil {
		return secret.String{}, err
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := a.client.Do(request)
	if err != nil {
		return secret.String{}, err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return secret.String{}, fmt.Errorf("spot's server answered %d", response.StatusCode)
	}

	var created exchangeResponse

	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(&created); err != nil {
		return secret.String{}, fmt.Errorf("read spot's server: %w", err)
	}

	if created.Session == "" {
		return secret.String{}, errNoSession
	}

	return secret.New(created.Session), nil
}

func (a *Auth) succeed(current *attempt, session secret.String) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.attempt != current {
		return false
	}

	a.stopAttempt()
	a.session = session
	a.state = State{Status: StatusSignedIn}

	if err := a.Sessions.Save(session); err != nil {
		slog.WarnContext(a.ctx, "sign-in will not survive a restart", "err", err)
	}

	return true
}

func (a *Auth) fail(current *attempt, reason Error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.attempt != current {
		return
	}

	a.stopAttempt()
	a.state = a.settled(reason)
}

func (a *Auth) settled(reason Error) State {
	if a.session.IsEmpty() {
		return State{Status: StatusSignedOut, Error: reason}
	}

	return State{Status: StatusSignedIn, Error: reason}
}

func (a *Auth) stopAttempt() {
	if a.attempt != nil {
		a.attempt.cancel()
	}

	a.attempt = nil
}
