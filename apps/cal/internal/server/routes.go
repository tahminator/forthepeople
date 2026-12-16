package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/handler"
	"github.com/tahminator/forthepeople/apps/cal/internal/mcpserver"
)

type Handlers struct {
	Auth           *handler.AuthHandler
	Push           *handler.PushHandler
	Notifications  *handler.NotificationHandler
	Version        *handler.VersionHandler
	Terms          *handler.TermsHandler
	AdminUsers     *handler.AdminUserHandler
	Deletion       *handler.AccountDeletionHandler
	Accounts       *handler.AccountHandler
	Calendars      *handler.CalendarHandler
	Events         *handler.EventHandler
	EventDrafts    *handler.EventDraftHandler
	Contacts       *handler.ContactHandler
	FreeBusy       *handler.FreeBusyHandler
	Sync           *handler.SyncHandler
	Embed          *handler.EmbedHandler
	OAuth          *handler.OAuthHandler
	OAuthConsent   *handler.OAuthConsentHandler
	MCP            http.Handler
	RequireSession func(ctx huma.Context, next func(huma.Context))
	SPA            http.Handler
	EmbedPage      http.Handler
}

func RegisterRoutes(mux *http.ServeMux, api huma.API, h Handlers) {
	mux.HandleFunc("GET /auth/google/login", h.Auth.Login)
	mux.HandleFunc("GET /auth/google/callback", h.Auth.Callback)
	mux.HandleFunc("GET /accounts/google/start", h.Accounts.GoogleStart)
	mux.HandleFunc("GET /accounts/google/callback", h.Accounts.GoogleCallback)
	mux.HandleFunc("GET /accounts/google/finish", h.Accounts.GoogleFinish)

	h.Version.Register(api)
	h.Embed.Register(api)

	session := huma.NewGroup(api, "/api")
	session.UseMiddleware(h.RequireSession)
	h.Auth.Register(session)
	h.Terms.Register(session)
	h.Deletion.Register(session)

	authed := huma.NewGroup(session)
	authed.UseMiddleware(RequireTerms(api))
	h.Push.Register(authed)
	h.Notifications.Register(authed)
	h.Accounts.Register(authed)
	h.Calendars.Register(authed)
	h.Events.Register(authed)
	h.EventDrafts.Register(authed)
	h.Contacts.Register(authed)
	h.FreeBusy.Register(authed)
	h.Sync.Register(authed)
	h.OAuthConsent.Register(authed)

	admin := huma.NewGroup(authed, "/admin")
	admin.UseMiddleware(RequireAdmin(api))
	h.AdminUsers.Register(admin)

	handler.DocumentOAuth(api)
	mcpserver.Document(api)

	if h.OAuth != nil {
		registerOAuthRoutes(mux, h.OAuth)
	}

	if h.MCP != nil {
		mux.Handle("POST /mcp", h.MCP)
		mux.Handle("OPTIONS /mcp", http.HandlerFunc(h.OAuth.Preflight))
		mux.Handle("/mcp", methodNotAllowed("POST"))
	}

	if h.EmbedPage != nil {
		mux.Handle("GET /embed/event", h.EmbedPage)
		mux.Handle("/embed/", methodNotAllowed("GET"))
	} else {
		mux.Handle("/embed/", http.NotFoundHandler())
	}

	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/oauth/", http.NotFoundHandler())
	mux.Handle("/.well-known/", http.NotFoundHandler())

	if h.SPA != nil {
		mux.Handle("/", h.SPA)
	}
}

func registerOAuthRoutes(mux *http.ServeMux, oauth *handler.OAuthHandler) {
	mux.HandleFunc("GET "+handler.ResourceMetadataPath, oauth.ResourceMetadata)
	mux.HandleFunc("GET "+handler.EmbedResourceMetadataPath, oauth.EmbedResourceMetadata)
	mux.HandleFunc("GET /.well-known/oauth-protected-resource", oauth.ResourceMetadata)
	mux.HandleFunc("GET "+handler.AuthorizationServerPath, oauth.ServerMetadata)
	mux.HandleFunc("GET /.well-known/openid-configuration", oauth.ServerMetadata)

	mux.HandleFunc("GET /oauth/authorize", oauth.Authorize)
	mux.HandleFunc("POST /oauth/token", oauth.Token)
	mux.HandleFunc("POST /oauth/register", oauth.Register)
	mux.HandleFunc("POST /oauth/revoke", oauth.Revoke)

	for _, path := range []string{
		"/oauth/token",
		"/oauth/register",
		"/oauth/revoke",
		handler.ResourceMetadataPath,
		handler.EmbedResourceMetadataPath,
		handler.AuthorizationServerPath,
	} {
		mux.HandleFunc("OPTIONS "+path, oauth.Preflight)
	}
}

func methodNotAllowed(allow string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})
}
