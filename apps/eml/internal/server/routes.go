package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/handler"
	"github.com/tahminator/forthepeople/apps/eml/internal/mcpserver"
)

type Handlers struct {
	Auth           *handler.AuthHandler
	Push           *handler.PushHandler
	Notifications  *handler.NotificationHandler
	Version        *handler.VersionHandler
	Terms          *handler.TermsHandler
	AdminUsers     *handler.AdminUserHandler
	Deletion       *handler.AccountDeletionHandler
	Mailboxes      *handler.MailboxHandler
	Cal            *handler.CalHandler
	Threads        *handler.ThreadHandler
	Drafts         *handler.DraftHandler
	OAuth          *handler.OAuthHandler
	OAuthConsent   *handler.OAuthConsentHandler
	MCP            http.Handler
	RequireSession func(ctx huma.Context, next func(huma.Context))
	SPA            http.Handler
}

func RegisterRoutes(mux *http.ServeMux, api huma.API, h Handlers) {
	mux.HandleFunc("GET /auth/google/login", h.Auth.Login)
	mux.HandleFunc("GET /auth/google/callback", h.Auth.Callback)
	mux.HandleFunc("GET /mailboxes/google/start", h.Mailboxes.GoogleStart)
	mux.HandleFunc("GET /mailboxes/google/callback", h.Mailboxes.GoogleCallback)
	mux.HandleFunc("GET /mailboxes/google/finish", h.Mailboxes.GoogleFinish)
	mux.HandleFunc("GET /cal/connect/start", h.Cal.ConnectStart)
	mux.HandleFunc("GET /cal/connect/callback", h.Cal.ConnectCallback)
	mux.HandleFunc("GET /cal/connect/finish", h.Cal.ConnectFinish)

	h.Version.Register(api)

	session := huma.NewGroup(api, "/api")
	session.UseMiddleware(h.RequireSession)
	h.Auth.Register(session)
	h.Terms.Register(session)
	h.Deletion.Register(session)

	authed := huma.NewGroup(session)
	authed.UseMiddleware(RequireTerms(api))
	h.Push.Register(authed)
	h.Notifications.Register(authed)
	h.Mailboxes.Register(authed)
	h.Cal.Register(authed)
	h.Threads.Register(authed)
	h.Drafts.Register(authed)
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

	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/oauth/", http.NotFoundHandler())
	mux.Handle("/.well-known/", http.NotFoundHandler())

	if h.SPA != nil {
		mux.Handle("/", h.SPA)
	}
}

func registerOAuthRoutes(mux *http.ServeMux, oauth *handler.OAuthHandler) {
	mux.HandleFunc("GET "+handler.ResourceMetadataPath, oauth.ResourceMetadata)
	mux.HandleFunc("GET /.well-known/oauth-protected-resource", oauth.ResourceMetadata)
	mux.HandleFunc("GET "+handler.AuthorizationServerPath, oauth.ServerMetadata)
	mux.HandleFunc("GET /.well-known/openid-configuration", oauth.ServerMetadata)

	mux.HandleFunc("GET /oauth/authorize", oauth.Authorize)
	mux.HandleFunc("POST /oauth/token", oauth.Token)
	mux.HandleFunc("POST /oauth/register", oauth.Register)
	mux.HandleFunc("POST /oauth/revoke", oauth.Revoke)

	for _, path := range []string{"/oauth/token", "/oauth/register", "/oauth/revoke", handler.ResourceMetadataPath, handler.AuthorizationServerPath} {
		mux.HandleFunc("OPTIONS "+path, oauth.Preflight)
	}
}

func methodNotAllowed(allow string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})
}
