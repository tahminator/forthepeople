package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/tahminator/forthepeople/apps/spot/internal/settings"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

const maxBodySize = 64 << 10

type Auth interface {
	Session() spotify.Session
	SignIn(clientID string) error
	SignOut()
	AccessToken() (string, error)
}

type Player interface {
	Play(ctx context.Context, deviceID, link string) error
}

type SettingsStore interface {
	Load() (settings.Settings, error)
	Save(settings.Settings) error
}

type Options struct {
	Auth     Auth
	Player   Player
	Settings SettingsStore
	CopyText func(string) error
	WebDir   string
}

type server struct {
	Options
}

type sessionResponse struct {
	Status      spotify.Status `json:"status"`
	Error       string         `json:"error,omitempty"`
	ClientID    string         `json:"clientId"`
	RedirectURI string         `json:"redirectUri"`
}

type signInRequest struct {
	ClientID string `json:"clientId"`
}

type tokenResponse struct {
	AccessToken string `json:"accessToken"`
}

type playRequest struct {
	DeviceID string `json:"deviceId"`
	Track    string `json:"track"`
}

type clipboardRequest struct {
	Text string `json:"text"`
}

type problem struct {
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func New(options Options) http.Handler {
	s := server{Options: options}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/session", s.session)
	mux.HandleFunc("POST /api/session", s.signIn)
	mux.HandleFunc("DELETE /api/session", s.signOut)
	mux.HandleFunc("POST /api/token", s.token)
	mux.HandleFunc("POST /api/play", s.play)
	mux.HandleFunc("POST /api/clipboard", s.clipboard)
	mux.HandleFunc("/api/", http.NotFound)
	mux.Handle("/", httpkit.NewSPA(options.WebDir, httpkit.SPAOptions{}))

	return mux
}

func (s server) session(w http.ResponseWriter, _ *http.Request) {
	saved, err := s.Settings.Load()
	if err != nil {
		writeError(w, err)

		return
	}

	session := s.Auth.Session()
	response := sessionResponse{
		Status:      session.Status,
		ClientID:    saved.ClientID,
		RedirectURI: spotify.RedirectURI,
	}

	if session.Err != nil {
		response.Error = session.Err.Error()
	}

	writeJSON(w, http.StatusOK, response)
}

func (s server) signIn(w http.ResponseWriter, r *http.Request) {
	var request signInRequest

	if !readJSON(w, r, &request) {
		return
	}

	clientID := strings.TrimSpace(request.ClientID)

	if err := s.Auth.SignIn(clientID); err != nil {
		writeError(w, err)

		return
	}

	if err := s.Settings.Save(settings.Settings{ClientID: clientID}); err != nil {
		writeError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s server) signOut(w http.ResponseWriter, _ *http.Request) {
	s.Auth.SignOut()
	w.WriteHeader(http.StatusNoContent)
}

func (s server) token(w http.ResponseWriter, _ *http.Request) {
	token, err := s.Auth.AccessToken()
	if err != nil {
		writeError(w, err)

		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, tokenResponse{AccessToken: token})
}

func (s server) play(w http.ResponseWriter, r *http.Request) {
	var request playRequest

	if !readJSON(w, r, &request) {
		return
	}

	if err := s.Player.Play(r.Context(), request.DeviceID, request.Track); err != nil {
		writeError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s server) clipboard(w http.ResponseWriter, r *http.Request) {
	var request clipboardRequest

	if !readJSON(w, r, &request) {
		return
	}

	if err := s.CopyText(request.Text); err != nil {
		writeError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodySize)).Decode(target)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, problem{
			Status: http.StatusBadRequest,
			Detail: "spot couldn't read its own request: " + err.Error(),
		})

		return false
	}

	return true
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway

	switch {
	case errors.Is(err, spotify.ErrInvalidClientID), errors.Is(err, spotify.ErrInvalidTrack):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, spotify.ErrSignedOut):
		status = http.StatusUnauthorized
	}

	writeJSON(w, status, problem{Status: status, Detail: err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
