package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/settings"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/signin"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

const maxBodySize = 64 << 10

type Auth interface {
	Session() signin.Session
	SignIn(clientID string) error
	SignOut() error
	AccessToken(ctx context.Context) (spotify.Tokens, error)
}

type Options struct {
	Auth    Auth
	WebDir  string
	Version string
}

type server struct {
	Options
}

type me struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	Name          *string   `json:"name"`
	IsAdmin       bool      `json:"isAdmin"`
	TermsAccepted bool      `json:"termsAccepted"`
}

type versionResponse struct {
	Version string `json:"version"`
}

type spotifyStatus struct {
	Account *settings.Account `json:"account,omitempty"`
}

type tokenResponse struct {
	AccessToken string    `json:"accessToken"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

type signInResponse struct {
	Status      signin.Status `json:"status"`
	Error       string        `json:"error,omitempty"`
	ClientID    string        `json:"clientId"`
	RedirectURI string        `json:"redirectUri"`
}

type signInRequest struct {
	ClientID string `json:"clientId"`
}

type problem struct {
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func New(options Options) http.Handler {
	s := server{Options: options}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /version", s.version)
	mux.HandleFunc("GET /api/me", s.me)
	mux.HandleFunc("GET /api/spotify", s.spotify)
	mux.HandleFunc("DELETE /api/spotify", s.signOut)
	mux.HandleFunc("POST /api/spotify/token", s.token)
	mux.HandleFunc("GET /api/desktop/sign-in", s.signInStatus)
	mux.HandleFunc("POST /api/desktop/sign-in", s.signIn)
	mux.HandleFunc("DELETE /api/desktop/sign-in", s.signOut)
	mux.HandleFunc("/api/", http.NotFound)
	mux.Handle("/", httpkit.NewSPA(options.WebDir, httpkit.SPAOptions{}))

	return mux
}

func (s server) version(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, versionResponse{Version: s.Version})
}

func (server) me(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, me{TermsAccepted: true})
}

func (s server) spotify(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, spotifyStatus{Account: s.Auth.Session().Account})
}

func (s server) signInStatus(w http.ResponseWriter, _ *http.Request) {
	session := s.Auth.Session()
	response := signInResponse{
		Status:      session.Status,
		ClientID:    session.ClientID,
		RedirectURI: signin.RedirectURI,
	}

	if session.Err != nil {
		response.Error = session.Err.Error()
	}

	writeJSON(w, http.StatusOK, response)
}

func (s server) signIn(w http.ResponseWriter, r *http.Request) {
	var request signInRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodySize)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, problem{Status: http.StatusBadRequest, Detail: "spot couldn't read its own request"})

		return
	}

	if err := s.Auth.SignIn(strings.TrimSpace(request.ClientID)); err != nil {
		writeError(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s server) signOut(w http.ResponseWriter, r *http.Request) {
	if err := s.Auth.SignOut(); err != nil {
		writeError(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s server) token(w http.ResponseWriter, r *http.Request) {
	tokens, err := s.Auth.AccessToken(r.Context())
	if err != nil {
		writeError(w, r, err)

		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, tokenResponse{AccessToken: tokens.Access.Reveal(), ExpiresAt: tokens.ExpiresAt})
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusBadGateway

	switch {
	case errors.Is(err, signin.ErrInvalidClientID):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, signin.ErrNoClientID):
		status = http.StatusServiceUnavailable
	case errors.Is(err, signin.ErrSignedOut):
		status = http.StatusNotFound
	default:
		slog.WarnContext(r.Context(), "request failed", "err", err)
	}

	writeJSON(w, status, problem{Status: status, Detail: err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
