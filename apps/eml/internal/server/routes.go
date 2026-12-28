package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/handler"
	"github.com/tahminator/forthepeople/apps/eml/internal/mcpserver"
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
	Notifications  *handler.NotificationHandler
	Version        *httpkit.VersionHandler
	Terms          *users.MeHandler
	SSO            *session.SSOHandler
	Deletion       *users.AccountDeletionHandler
	Mailboxes      *handler.MailboxHandler
	Cal            *handler.CalHandler
	Threads        *handler.ThreadHandler
	Unsubscribe    *handler.UnsubscribeHandler
	Drafts         *handler.DraftHandler
	SenderLogos    *handler.SenderLogoHandler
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
	mux.HandleFunc("GET /mailboxes/google/start", h.Mailboxes.GoogleStart)
	mux.HandleFunc("GET /mailboxes/google/callback", h.Mailboxes.GoogleCallback)
	mux.HandleFunc("GET /mailboxes/google/finish", h.Mailboxes.GoogleFinish)
	mux.HandleFunc("GET /cal/connect/start", h.Cal.ConnectStart)
	mux.HandleFunc("GET /cal/connect/callback", h.Cal.ConnectCallback)
	mux.HandleFunc("GET /cal/connect/finish", h.Cal.ConnectFinish)

	h.Version.Register(api)

	signedIn := huma.NewGroup(api, "/api")
	signedIn.UseMiddleware(h.RequireSession)
	h.Auth.Register(signedIn)
	h.Terms.Register(signedIn, handler.TermsDescription)
	h.Deletion.Register(signedIn)

	authed := huma.NewGroup(signedIn)
	authed.UseMiddleware(session.RequireTerms(api, domain.App, domain.TermsUpdatedAt))
	h.Push.Register(authed)
	h.Notifications.Register(authed)
	h.Mailboxes.Register(authed)
	h.Cal.Register(authed)
	h.Threads.Register(authed)
	h.Unsubscribe.Register(authed)
	h.Drafts.Register(authed)
	h.SenderLogos.Register(authed)

	mcpkit.DocumentResources(api, Resources("", envconfig.DefaultSSOURL)...)
	mcpserver.Document(api)

	mcpkit.RegisterResources(mux, h.Resources...)

	if h.MCP != nil {
		mcpkit.RegisterRoute(mux, h.MCP)
	}

	httpkit.RegisterFallbacks(mux, h.SPA)
}
