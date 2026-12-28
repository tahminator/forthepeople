package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/handler"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/mcpserver"
	"github.com/tahminator/forthepeople/internal/envconfig"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type Handlers struct {
	Auth           *session.AuthHandler
	Push           *pushsub.Handler
	Version        *httpkit.VersionHandler
	Terms          *users.MeHandler
	SSO            *session.SSOHandler
	Deletion       *users.AccountDeletionHandler
	Credentials    *handler.CredentialHandler
	Resources      []mcpkit.Resource
	MCP            http.Handler
	RequireSession func(ctx huma.Context, next func(huma.Context))
	SPA            http.Handler
}

func RegisterRoutes(mux *http.ServeMux, api huma.API, h Handlers) {
	mux.HandleFunc("GET /auth/google/login", h.Auth.Login)
	mux.HandleFunc("GET /auth/google/callback", h.Auth.Callback)
	mux.HandleFunc("POST /auth/events", h.SSO.Events)
	mux.HandleFunc("GET /auth/admin", h.SSO.Access)
	mux.HandleFunc("GET /auth/apps", h.SSO.Apps)

	h.Version.Register(api)

	signedIn := huma.NewGroup(api, "/api")
	signedIn.UseMiddleware(h.RequireSession)
	h.Auth.Register(signedIn)
	h.Terms.Register(signedIn, handler.TermsDescription)
	h.Deletion.Register(signedIn)

	authed := huma.NewGroup(signedIn)
	authed.UseMiddleware(session.RequireTerms(api, domain.App, domain.TermsUpdatedAt))
	h.Push.Register(authed)
	h.Credentials.Register(authed)

	mcpkit.DocumentResources(api, Resources("", envconfig.DefaultSSOURL)...)
	mcpserver.Document(api)

	mcpkit.RegisterResources(mux, h.Resources...)

	if h.MCP != nil {
		mcpkit.RegisterRoute(mux, h.MCP)
	}

	httpkit.RegisterFallbacks(mux, h.SPA)
}
