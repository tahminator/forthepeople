package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/signin"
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

type Options struct {
	Auth      Auth
	ServerURL *url.URL
	OpenURL   func(string) error
	WebDir    string
	Version   string
}

type server struct {
	Options
}

type versionResponse struct {
	Version string `json:"version"`
}

type signInResponse struct {
	Status signin.Status `json:"status"`
	Error  signin.Error  `json:"error,omitempty"`
}

type problem struct {
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func New(options Options) http.Handler {
	s := server{Options: options}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /version", s.version)
	mux.HandleFunc("GET /api/desktop/sign-in", s.signInStatus)
	mux.HandleFunc("POST /api/desktop/sign-in", s.signIn)
	mux.HandleFunc("DELETE /api/desktop/sign-in", s.cancelSignIn)
	mux.HandleFunc("POST /api/desktop/connect-spotify", s.connectSpotify)
	mux.HandleFunc("/api/desktop/", http.NotFound)
	mux.HandleFunc("/api/", s.forward)
	mux.Handle("/", httpkit.NewSPA(options.WebDir, httpkit.SPAOptions{}))

	return mux
}

func (s server) version(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, versionResponse{Version: s.Version})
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

func writeProblem(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, problem{Status: status, Detail: detail})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
