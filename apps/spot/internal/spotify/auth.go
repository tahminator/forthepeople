package spotify

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

const (
	RedirectURI = "http://127.0.0.1:43117/callback"

	callbackAddress = "127.0.0.1:43117"
	anyPortAddress  = "127.0.0.1:0"
	signInTimeout   = 10 * time.Minute
	requestTimeout  = 15 * time.Second
)

var (
	ErrInvalidClientID = errors.New("a Spotify Client ID is 32 letters and numbers")
	ErrSignedOut       = errors.New("sign in with Spotify first")

	errRefused       = errors.New("the sign-in was refused")
	errSignInExpired = errors.New("sign-in took too long, so try again")

	clientIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

	scopes = []string{
		"streaming",
		"user-read-email",
		"user-read-private",
		"user-read-playback-state",
		"user-modify-playback-state",
	}
)

type Status string

const (
	StatusSignedOut Status = "signed_out"
	StatusWaiting   Status = "waiting"
	StatusSignedIn  Status = "signed_in"
)

type Session struct {
	Status Status
	Err    error
}

type Auth struct {
	ctx      context.Context
	endpoint oauth2.Endpoint
	openURL  func(string) error

	mu      sync.Mutex
	session Session
	source  oauth2.TokenSource
	attempt *attempt
}

type attempt struct {
	config   *oauth2.Config
	state    string
	verifier string
	cancel   context.CancelFunc
}

func DefaultEndpoint() oauth2.Endpoint {
	endpoint := endpoints.Spotify
	endpoint.AuthStyle = oauth2.AuthStyleInParams

	return endpoint
}

func NewAuth(ctx context.Context, endpoint oauth2.Endpoint, openURL func(string) error) *Auth {
	client := &http.Client{Timeout: requestTimeout}

	return &Auth{
		ctx:      context.WithValue(ctx, oauth2.HTTPClient, client),
		endpoint: endpoint,
		openURL:  openURL,
		session:  Session{Status: StatusSignedOut},
	}
}

func (a *Auth) Session() Session {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.session
}

func (a *Auth) SignIn(clientID string) error {
	if !clientIDPattern.MatchString(clientID) {
		return ErrInvalidClientID
	}

	a.SignOut()

	listener, err := listen(a.ctx)
	if err != nil {
		return fmt.Errorf("listen for Spotify's reply: %w", err)
	}

	ctx, cancel := context.WithTimeout(a.ctx, signInTimeout)
	current := &attempt{
		config: &oauth2.Config{
			ClientID:    clientID,
			Endpoint:    a.endpoint,
			RedirectURL: fmt.Sprintf("http://%s/callback", listener.Addr()),
			Scopes:      scopes,
		},
		state:    oauth2.GenerateVerifier(),
		verifier: oauth2.GenerateVerifier(),
		cancel:   cancel,
	}

	a.mu.Lock()
	a.attempt = current
	a.session = Session{Status: StatusWaiting}
	a.mu.Unlock()

	go a.receive(ctx, listener, current)

	url := current.config.AuthCodeURL(current.state, oauth2.S256ChallengeOption(current.verifier))

	if err := a.openURL(url); err != nil {
		err = fmt.Errorf("open your browser: %w", err)
		a.finish(current, nil, err)

		return err
	}

	return nil
}

func (a *Auth) SignOut() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.attempt != nil {
		a.attempt.cancel()
	}

	a.attempt = nil
	a.source = nil
	a.session = Session{Status: StatusSignedOut}
}

func (a *Auth) AccessToken() (string, error) {
	a.mu.Lock()
	source := a.source
	a.mu.Unlock()

	if source == nil {
		return "", ErrSignedOut
	}

	token, err := source.Token()
	if err != nil {
		return "", fmt.Errorf("get a Spotify token: %w", err)
	}

	return token.AccessToken, nil
}

func (a *Auth) receive(ctx context.Context, listener net.Listener, current *attempt) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		a.callback(w, r, current)
	})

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

	a.finish(current, nil, err)
}

func (a *Auth) callback(w http.ResponseWriter, r *http.Request, current *attempt) {
	query := r.URL.Query()

	if subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(current.state)) != 1 {
		http.Error(w, "This sign-in link is not from spot.", http.StatusBadRequest)

		return
	}

	token, err := current.exchange(a.ctx, query.Get("code"), query.Get("error"))
	a.finish(current, token, err)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("Couldn't sign in. Go back to spot to see why."))

		return
	}

	_, _ = w.Write([]byte("You're signed in. You can close this tab and go back to spot."))
}

func (c *attempt) exchange(ctx context.Context, code, denied string) (*oauth2.Token, error) {
	if denied != "" {
		return nil, fmt.Errorf("%w: %s", errRefused, denied)
	}

	token, err := c.config.Exchange(ctx, code, oauth2.VerifierOption(c.verifier))
	if err != nil {
		return nil, fmt.Errorf("finish signing in: %w", err)
	}

	return token, nil
}

func (a *Auth) finish(current *attempt, token *oauth2.Token, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.attempt != current {
		return
	}

	a.attempt = nil

	if token == nil {
		a.session = Session{Status: StatusSignedOut, Err: err}
	} else {
		a.session = Session{Status: StatusSignedIn}
		a.source = current.config.TokenSource(a.ctx, token)
	}

	current.cancel()
}

func listen(ctx context.Context) (net.Listener, error) {
	var config net.ListenConfig

	listener, err := config.Listen(ctx, "tcp", callbackAddress)
	if err == nil {
		return listener, nil
	}

	return config.Listen(ctx, "tcp", anyPortAddress)
}
