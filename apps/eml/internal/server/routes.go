package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/eml/internal/handler"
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
	Threads        *handler.ThreadHandler
	Drafts         *handler.DraftHandler
	RequireSession func(ctx huma.Context, next func(huma.Context))
	SPA            http.Handler
}

func RegisterRoutes(mux *http.ServeMux, api huma.API, h Handlers) {
	mux.HandleFunc("GET /auth/google/login", h.Auth.Login)
	mux.HandleFunc("GET /auth/google/callback", h.Auth.Callback)
	mux.HandleFunc("GET /mailboxes/google/start", h.Mailboxes.GoogleStart)
	mux.HandleFunc("GET /mailboxes/google/callback", h.Mailboxes.GoogleCallback)
	mux.HandleFunc("GET /mailboxes/google/finish", h.Mailboxes.GoogleFinish)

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
	h.Threads.Register(authed)
	h.Drafts.Register(authed)

	admin := huma.NewGroup(authed, "/admin")
	admin.UseMiddleware(RequireAdmin(api))
	h.AdminUsers.Register(admin)

	mux.Handle("/api/", http.NotFoundHandler())

	if h.SPA != nil {
		mux.Handle("/", h.SPA)
	}
}
