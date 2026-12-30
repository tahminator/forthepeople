package signin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"sync"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/settings"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	RedirectURI = "http://127.0.0.1:43117/callback"

	callbackAddress = "127.0.0.1:43117"
	anyPortAddress  = "127.0.0.1:0"
	signInTimeout   = 10 * time.Minute
	requestTimeout  = 15 * time.Second
	expiryMargin    = 5 * time.Minute
)

var (
	ErrInvalidClientID = errors.New("a Spotify Client ID is 32 letters and numbers")
	ErrNoClientID      = errors.New("spot’s server didn’t answer, so try again later or use your own Client ID")
	ErrSignedOut       = errors.New("connect Spotify to spot first")

	errRefused       = errors.New("the sign-in was refused")
	errSignInExpired = errors.New("sign-in took too long, so try again")

	clientIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

type Status string

const (
	StatusSignedOut Status = "signed_out"
	StatusWaiting   Status = "waiting"
	StatusSignedIn  Status = "signed_in"
)

type SettingsStore interface {
	Load() (settings.Settings, error)
	Save(saved settings.Settings) error
}

type TokenStore interface {
	Load() (secret.String, error)
	Save(refresh secret.String) error
	Delete() error
}

type HostedServer interface {
	ClientID(ctx context.Context) (string, error)
	ReportSignIn(ctx context.Context, access secret.String) error
}

type Options struct {
	Endpoint oauth2.Endpoint
	APIURL   string
	OpenURL  func(string) error
	Hosted   HostedServer
	Settings SettingsStore
	Tokens   TokenStore
}

type Session struct {
	Status   Status
	ClientID string
	Account  *settings.Account
	Err      error
}

type Auth struct {
	Options

	ctx    context.Context
	client *http.Client
	api    *spotify.API

	mu      sync.Mutex
	session Session
	attempt *attempt

	tokenMu sync.Mutex
	tokens  spotify.Tokens
}

func New(ctx context.Context, options Options) (*Auth, error) {
	saved, err := options.Settings.Load()
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}

	client := &http.Client{Timeout: requestTimeout}
	auth := &Auth{
		Options: options,
		ctx:     ctx,
		client:  client,
		api:     spotify.NewAPI(options.APIURL, client),
		session: Session{Status: StatusSignedOut, ClientID: saved.ClientID},
	}

	if saved.Account == nil {
		return auth, nil
	}

	refresh, err := options.Tokens.Load()
	if err != nil {
		slog.WarnContext(ctx, "saved sign-in unavailable", "err", err)

		return auth, nil
	}

	if !refresh.IsEmpty() {
		auth.tokens.Refresh = refresh
		auth.session.Status = StatusSignedIn
		auth.session.Account = saved.Account
	}

	return auth, nil
}

func (a *Auth) Session() Session {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.session
}

func (a *Auth) SignIn(ownClientID string) error {
	clientID, err := a.chooseClientID(ownClientID)
	if err != nil {
		return err
	}

	if err := a.SignOut(); err != nil {
		return err
	}

	if err := a.Settings.Save(settings.Settings{ClientID: clientID}); err != nil {
		return fmt.Errorf("save the Client ID: %w", err)
	}

	listener, err := listen(a.ctx)
	if err != nil {
		return fmt.Errorf("listen for Spotify's reply: %w", err)
	}

	ctx, cancel := context.WithTimeout(a.ctx, signInTimeout)
	current := &attempt{
		auth:     a,
		clientID: clientID,
		oauth:    a.oauth(clientID, fmt.Sprintf("http://%s/callback", listener.Addr())),
		state:    oauth2.GenerateVerifier(),
		verifier: oauth2.GenerateVerifier(),
		cancel:   cancel,
	}

	a.mu.Lock()
	a.attempt = current
	a.session = Session{Status: StatusWaiting, ClientID: clientID}
	a.mu.Unlock()

	go current.receive(ctx, listener)

	if err := a.OpenURL(current.oauth.AuthorizeURL(current.state, oauth2.S256ChallengeOption(current.verifier))); err != nil {
		err = fmt.Errorf("open your browser: %w", err)
		a.fail(current, err)

		return err
	}

	return nil
}

func (a *Auth) chooseClientID(own string) (string, error) {
	if own != "" {
		if !clientIDPattern.MatchString(own) {
			return "", ErrInvalidClientID
		}

		return own, nil
	}

	hosted, err := a.Hosted.ClientID(a.ctx)
	if err == nil && clientIDPattern.MatchString(hosted) {
		return hosted, nil
	}

	slog.WarnContext(a.ctx, "no Client ID from spot's server", "err", err)

	if saved := a.Session().ClientID; saved != "" {
		return saved, nil
	}

	return "", ErrNoClientID
}

func (a *Auth) SignOut() error {
	a.tokenMu.Lock()
	defer a.tokenMu.Unlock()

	return a.forget()
}

func (a *Auth) AccessToken(ctx context.Context) (spotify.Tokens, error) {
	a.tokenMu.Lock()
	defer a.tokenMu.Unlock()

	if a.tokens.Refresh.IsEmpty() {
		return spotify.Tokens{}, ErrSignedOut
	}

	if time.Until(a.tokens.ExpiresAt) > expiryMargin {
		return a.tokens, nil
	}

	tokens, err := a.oauth(a.Session().ClientID, RedirectURI).Refresh(context.WithoutCancel(ctx), a.tokens.Refresh)
	if errors.Is(err, spotify.ErrRevoked) {
		return spotify.Tokens{}, errors.Join(ErrSignedOut, a.forget())
	}

	if err != nil {
		return spotify.Tokens{}, err
	}

	a.keep(tokens)

	return tokens, nil
}

func (a *Auth) Report() {
	session := a.Session()
	if session.Status != StatusSignedIn {
		return
	}

	hosted, err := a.Hosted.ClientID(a.ctx)
	if err == nil && hosted != session.ClientID {
		return
	}

	if err == nil {
		err = a.reportSignIn()
	}

	if err != nil {
		slog.InfoContext(a.ctx, "sign-in not reported to spot's server", "err", err)
	}
}

func (a *Auth) reportSignIn() error {
	tokens, err := a.AccessToken(a.ctx)
	if err != nil {
		return err
	}

	return a.Hosted.ReportSignIn(a.ctx, tokens.Access)
}

func (a *Auth) forget() error {
	a.mu.Lock()

	if a.attempt != nil {
		a.attempt.cancel()
	}

	a.attempt = nil
	a.session = Session{Status: StatusSignedOut, ClientID: a.session.ClientID}
	clientID := a.session.ClientID
	a.mu.Unlock()

	a.tokens = spotify.Tokens{}

	return errors.Join(a.Tokens.Delete(), a.Settings.Save(settings.Settings{ClientID: clientID}))
}

func (a *Auth) keep(tokens spotify.Tokens) {
	a.tokens = tokens

	if err := a.Tokens.Save(tokens.Refresh); err != nil {
		slog.WarnContext(a.ctx, "sign-in will not survive a restart", "err", err)
	}
}

func (a *Auth) succeed(current *attempt, tokens spotify.Tokens, profile spotify.Profile) error {
	a.tokenMu.Lock()
	defer a.tokenMu.Unlock()

	account := &settings.Account{ID: profile.ID, DisplayName: profile.Name(), ConnectedAt: time.Now().UTC()}

	if !a.finish(current, Session{Status: StatusSignedIn, ClientID: current.clientID, Account: account}) {
		return errSignInExpired
	}

	a.keep(tokens)

	if err := a.Settings.Save(settings.Settings{ClientID: current.clientID, Account: account}); err != nil {
		slog.WarnContext(a.ctx, "account not saved", "err", err)
	}

	go a.Report()

	return nil
}

func (a *Auth) fail(current *attempt, err error) {
	a.finish(current, Session{Status: StatusSignedOut, ClientID: current.clientID, Err: err})
}

func (a *Auth) finish(current *attempt, session Session) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.attempt != current {
		return false
	}

	a.attempt = nil
	a.session = session
	current.cancel()

	return true
}

func (a *Auth) oauth(clientID, redirectURL string) *spotify.OAuth {
	return spotify.NewOAuth(a.client, a.Endpoint, clientID, secret.String{}, redirectURL)
}

func listen(ctx context.Context) (net.Listener, error) {
	var config net.ListenConfig

	listener, err := config.Listen(ctx, "tcp", callbackAddress)
	if err == nil {
		return listener, nil
	}

	return config.Listen(ctx, "tcp", anyPortAddress)
}
