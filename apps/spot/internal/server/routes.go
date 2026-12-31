package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/spot/internal/config"
	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/handler"
	"github.com/tahminator/forthepeople/apps/spot/internal/mcpserver"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/oauthserver"
	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type Handlers struct {
	Auth           *session.AuthHandler
	Desktop        *handler.DesktopHandler
	Push           *pushsub.Handler
	Version        *httpkit.VersionHandler
	Terms          *users.MeHandler
	AdminUsers     *users.AdminUserHandler
	Deletion       *users.AccountDeletionHandler
	Spotify        *handler.SpotifyHandler
	People         *handler.PeopleHandler
	OAuth          *oauthserver.Handler
	OAuthConsent   *oauthserver.ConsentHandler
	MCP            http.Handler
	RequireSession func(ctx huma.Context, next func(huma.Context))
	SPA            http.Handler
}

func RegisterRoutes(mux *http.ServeMux, api huma.API, h Handlers) {
	mux.HandleFunc("GET /auth/google/login", h.Desktop.Login)
	mux.HandleFunc("GET /auth/google/callback", h.Desktop.Callback)
	mux.HandleFunc("GET /spotify/start", h.Spotify.ConnectStart)
	mux.HandleFunc("GET "+config.SpotifyCallbackPath, h.Spotify.ConnectCallback)
	mux.HandleFunc("GET /spotify/finish", h.Spotify.ConnectFinish)

	h.Version.Register(api)
	h.Desktop.RegisterPublic(api)

	signedIn := huma.NewGroup(api, "/api")
	signedIn.UseMiddleware(h.RequireSession)
	h.Auth.Register(signedIn)
	h.Terms.Register(signedIn, handler.TermsDescription)
	h.Deletion.Register(signedIn)

	authed := huma.NewGroup(signedIn)
	authed.UseMiddleware(session.RequireTerms(api, domain.App, domain.TermsUpdatedAt))
	h.Push.Register(authed)
	h.Spotify.Register(authed)
	h.OAuthConsent.Register(authed)

	admin := huma.NewGroup(authed, "/admin")
	admin.UseMiddleware(session.RequireAdmin(api))
	h.AdminUsers.Register(admin)
	h.People.RegisterAdmin(admin)

	oauthserver.Document(api, domain.Scopes(), OAuthResources(""))
	mcpserver.Document(api)

	if h.OAuth != nil {
		oauthserver.RegisterRoutes(mux, h.OAuth)
	}

	if h.MCP != nil {
		oauthserver.RegisterMCPRoute(mux, h.MCP, h.OAuth)
	}

	httpkit.RegisterFallbacks(mux, h.SPA)
}
