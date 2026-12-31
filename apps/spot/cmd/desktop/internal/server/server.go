package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/signin"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/taskbar"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/update"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	sessionCookie = "spot_session"
	connectPath   = "/spotify/start"
	logoutPath    = "/api/auth/logout"
	appHeader     = "X-Spot-App"
	appName       = "desktop"
)

type Auth interface {
	State() signin.State
	Session() secret.String
	SignIn() error
	Cancel()
	Forget(used secret.String)
}

type Updates interface {
	State() update.State
	Check() (update.State, error)
	Install()
}

type Player interface {
	ShowPlayback(playback taskbar.Playback)
}

type Startup interface {
	LaunchesAtStartup() (bool, error)
	SetLaunchAtStartup(enabled bool) error
}

type Options struct {
	Auth      Auth
	Player    Player
	Startup   Startup
	Updates   Updates
	ServerURL *url.URL
	OpenURL   func(string) error
	Web       fs.FS
	Hostname  string
	Version   string
}

type server struct {
	Options
}

type versionResponse struct {
	Version string `json:"version"`
}

type deviceResponse struct {
	Hostname string `json:"hostname"`
}

type signInResponse struct {
	Status signin.Status `json:"status"`
	Error  signin.Error  `json:"error,omitempty"`
}

type updateResponse struct {
	Status  update.Status `json:"status"`
	Version string        `json:"version,omitempty"`
}

type startupResponse struct {
	Enabled bool `json:"enabled"`
}

type playbackRequest struct {
	Playing   bool `json:"playing"`
	CanToggle bool `json:"canToggle"`
	CanSkip   bool `json:"canSkip"`
}

type problem struct {
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func New(options Options) http.Handler {
	s := server{Options: options}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /version", s.version)
	mux.HandleFunc("GET /api/desktop/device", s.device)
	mux.HandleFunc("GET /api/desktop/sign-in", s.signInStatus)
	mux.HandleFunc("POST /api/desktop/sign-in", s.signIn)
	mux.HandleFunc("DELETE /api/desktop/sign-in", s.cancelSignIn)
	mux.HandleFunc("POST /api/desktop/connect-spotify", s.connectSpotify)
	mux.HandleFunc("GET /api/desktop/update", s.updateStatus)
	mux.HandleFunc("POST /api/desktop/update/check", s.checkForUpdate)
	mux.HandleFunc("POST /api/desktop/update/install", s.installUpdate)
	mux.HandleFunc("GET /api/desktop/startup", s.startupStatus)
	mux.HandleFunc("POST /api/desktop/startup", s.setStartup(true))
	mux.HandleFunc("DELETE /api/desktop/startup", s.setStartup(false))
	mux.HandleFunc("PUT /api/desktop/playback", s.showPlayback)
	mux.HandleFunc("/api/desktop/", http.NotFound)
	mux.HandleFunc("/api/", s.forward)
	mux.Handle("/", httpkit.NewSPAFromFS(options.Web, httpkit.SPAOptions{}))

	return mux
}

func (s server) version(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, versionResponse{Version: s.Version})
}

func (s server) device(w http.ResponseWriter, _ *http.Request) {
	name, _, _ := strings.Cut(s.Hostname, ".")

	writeJSON(w, http.StatusOK, deviceResponse{Hostname: name})
}

func (s server) signInStatus(w http.ResponseWriter, _ *http.Request) {
	state := s.Auth.State()

	writeJSON(w, http.StatusOK, signInResponse{Status: state.Status, Error: state.Error})
}

func (s server) signIn(w http.ResponseWriter, r *http.Request) {
	if err := s.Auth.SignIn(); err != nil {
		slog.WarnContext(r.Context(), "start signing in", "err", err)
		writeProblem(w, http.StatusBadGateway, "spot couldn’t open your browser")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s server) cancelSignIn(w http.ResponseWriter, _ *http.Request) {
	s.Auth.Cancel()
	w.WriteHeader(http.StatusNoContent)
}

func (s server) connectSpotify(w http.ResponseWriter, r *http.Request) {
	if err := s.OpenURL(s.ServerURL.JoinPath(connectPath).String()); err != nil {
		slog.WarnContext(r.Context(), "open Spotify sign-in", "err", err)
		writeProblem(w, http.StatusBadGateway, "spot couldn’t open your browser")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s server) updateStatus(w http.ResponseWriter, _ *http.Request) {
	writeUpdate(w, s.Updates.State())
}

func (s server) checkForUpdate(w http.ResponseWriter, r *http.Request) {
	state, err := s.Updates.Check()
	if err != nil {
		slog.WarnContext(r.Context(), "check for an update", "err", err)
		writeProblem(w, http.StatusBadGateway, "spot couldn’t reach GitHub")

		return
	}

	writeUpdate(w, state)
}

func (s server) installUpdate(w http.ResponseWriter, _ *http.Request) {
	s.Updates.Install()
	writeUpdate(w, s.Updates.State())
}

func (s server) startupStatus(w http.ResponseWriter, r *http.Request) {
	enabled, err := s.Startup.LaunchesAtStartup()
	if err != nil {
		slog.WarnContext(r.Context(), "read launch at startup", "err", err)
		writeProblem(w, http.StatusInternalServerError, "spot couldn’t read your computer’s startup settings")

		return
	}

	writeJSON(w, http.StatusOK, startupResponse{Enabled: enabled})
}

func (s server) setStartup(want bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := s.Startup.SetLaunchAtStartup(want)

		enabled, statusErr := s.Startup.LaunchesAtStartup()
		if enabled != want || statusErr != nil {
			slog.WarnContext(r.Context(), "change launch at startup", "want", want, "err", errors.Join(err, statusErr))
			writeProblem(w, http.StatusConflict, "Your computer didn’t allow it. On a Mac, check Login Items in System Settings.")

			return
		}

		writeJSON(w, http.StatusOK, startupResponse{Enabled: enabled})
	}
}

func (s server) showPlayback(w http.ResponseWriter, r *http.Request) {
	var playback playbackRequest
	if err := json.NewDecoder(r.Body).Decode(&playback); err != nil {
		writeProblem(w, http.StatusBadRequest, "spot couldn’t read what is playing")

		return
	}

	s.Player.ShowPlayback(taskbar.Playback(playback))
	w.WriteHeader(http.StatusNoContent)
}

func (s server) forward(w http.ResponseWriter, r *http.Request) {
	session := s.Auth.Session()
	if session.IsEmpty() {
		writeProblem(w, http.StatusUnauthorized, "sign in to spot first")

		return
	}

	proxy := httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(s.ServerURL)
			dropBrowserHeaders(request.Out.Header)
			request.Out.Header.Set(appHeader, appName)
			request.Out.AddCookie(&http.Cookie{Name: sessionCookie, Value: session.Reveal(), Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		},
		ModifyResponse: func(response *http.Response) error {
			response.Header.Del("Set-Cookie")

			if response.StatusCode == http.StatusUnauthorized {
				s.Auth.Forget(session)
			}

			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.WarnContext(r.Context(), "reach spot's server", "err", err)
			writeProblem(w, http.StatusBadGateway, "spot’s server didn’t answer")
		},
	}

	proxy.ServeHTTP(w, r)

	if r.URL.Path == logoutPath {
		s.Auth.Forget(session)
	}
}

func dropBrowserHeaders(header http.Header) {
	for name := range header {
		if name == "Cookie" || name == "Origin" || name == "Referer" || strings.HasPrefix(name, "Sec-") {
			header.Del(name)
		}
	}
}

func writeUpdate(w http.ResponseWriter, state update.State) {
	writeJSON(w, http.StatusOK, updateResponse{Status: state.Status, Version: state.Version})
}

func writeProblem(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, problem{Status: status, Detail: detail})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
