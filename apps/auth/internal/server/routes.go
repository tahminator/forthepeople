package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/auth/internal/handler"
	"github.com/tahminator/forthepeople/apps/auth/internal/oauthserver"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/session"
)

type Handlers struct {
	Auth           *session.AuthHandler
	SSO            *handler.SSOHandler
	Requests       *handler.RequestHandler
	Me             *handler.MeHandler
	Admin          *handler.AdminHandler
	Version        *httpkit.VersionHandler
	Keys           http.Handler
	OAuth          *oauthserver.Handler
	OAuthConsent   *oauthserver.ConsentHandler
	RequireSession func(ctx huma.Context, next func(huma.Context))
	SPA            http.Handler
}

func RegisterRoutes(mux *http.ServeMux, api huma.API, h Handlers) {
	mux.HandleFunc("GET /auth/google/login", h.Auth.Login)
	mux.HandleFunc("GET /auth/google/callback", h.Auth.Callback)
	mux.HandleFunc("GET /sso/authorize", h.SSO.Authorize)
	mux.HandleFunc("POST /sso/token", h.SSO.Token)
	mux.HandleFunc("POST /sso/logout", h.SSO.Logout)
	mux.HandleFunc("POST /sso/leave", h.SSO.Leave)
	mux.Handle("/sso/", http.NotFoundHandler())
	mux.Handle("GET "+JWKSPath, h.Keys)
	oauthserver.RegisterRoutes(mux, h.OAuth)

	h.Version.Register(api)
	h.OAuth.Document(api)

	public := huma.NewGroup(api, "/api")
	h.Requests.RegisterPublic(public)

	signedIn := huma.NewGroup(api, "/api")
	signedIn.UseMiddleware(h.RequireSession)
	h.Me.Register(signedIn)
	h.Requests.Register(signedIn)
	h.OAuthConsent.Register(signedIn)

	admin := huma.NewGroup(signedIn, "/admin")
	h.Admin.Register(admin)

	httpkit.RegisterFallbacks(mux, h.SPA)
}

const (
	JWKSPath      = "/.well-known/jwks.json"
	AppConfigPath = "/internal/app-config"
)

func NewInternalMux(secrets *handler.AppSecretsHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+AppConfigPath, secrets.Get)

	return mux
}
