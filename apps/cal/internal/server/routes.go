package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/handler"
	"github.com/tahminator/forthepeople/apps/cal/internal/mcpserver"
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
	Travel         *handler.TravelHandler
	Version        *httpkit.VersionHandler
	Terms          *users.MeHandler
	SSO            *session.SSOHandler
	Deletion       *users.AccountDeletionHandler
	Accounts       *handler.AccountHandler
	Calendars      *handler.CalendarHandler
	Events         *handler.EventHandler
	EventDrafts    *handler.EventDraftHandler
	Contacts       *handler.ContactHandler
	FreeBusy       *handler.FreeBusyHandler
	Sync           *handler.SyncHandler
	Embed          *handler.EmbedHandler
	Resources      []mcpkit.Resource
	MCP            http.Handler
	RequireSession func(ctx huma.Context, next func(huma.Context))
	SPA            http.Handler
	EmbedPage      http.Handler
}

func RegisterRoutes(mux *http.ServeMux, api huma.API, h Handlers) {
	mux.HandleFunc("GET /auth/google/login", h.Auth.Login)
	mux.HandleFunc("GET /auth/google/callback", h.Auth.Callback)
	mux.HandleFunc("POST /auth/events", h.SSO.Events)
	mux.HandleFunc("GET /auth/admin", h.SSO.Access)
	mux.HandleFunc("GET /auth/apps", h.SSO.Apps)
	mux.HandleFunc("GET /accounts/google/start", h.Accounts.GoogleStart)
	mux.HandleFunc("GET /accounts/google/callback", h.Accounts.GoogleCallback)
	mux.HandleFunc("GET /accounts/google/finish", h.Accounts.GoogleFinish)

	h.Version.Register(api)
	h.Embed.Register(api)

	signedIn := huma.NewGroup(api, "/api")
	signedIn.UseMiddleware(h.RequireSession)
	h.Auth.Register(signedIn)
	h.Terms.Register(signedIn, handler.TermsDescription)
	h.Deletion.Register(signedIn)

	authed := huma.NewGroup(signedIn)
	authed.UseMiddleware(session.RequireTerms(api, domain.App, domain.TermsUpdatedAt))
	h.Push.Register(authed)
	h.Notifications.Register(authed)
	h.Travel.Register(authed)
	h.Accounts.Register(authed)
	h.Calendars.Register(authed)
	h.Events.Register(authed)
	h.EventDrafts.Register(authed)
	h.Contacts.Register(authed)
	h.FreeBusy.Register(authed)
	h.Sync.Register(authed)

	mcpkit.DocumentResources(api, Resources("", envconfig.DefaultSSOURL)...)
	mcpserver.Document(api)

	mcpkit.RegisterResources(mux, h.Resources...)

	if h.MCP != nil {
		mcpkit.RegisterRoute(mux, h.MCP)
	}

	if h.EmbedPage != nil {
		mux.Handle("GET /embed/event", h.EmbedPage)
		mux.Handle("/embed/", httpkit.MethodNotAllowed("GET"))
	} else {
		mux.Handle("/embed/", http.NotFoundHandler())
	}

	httpkit.RegisterFallbacks(mux, h.SPA)
}
