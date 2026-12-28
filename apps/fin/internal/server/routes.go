package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/handler"
	"github.com/tahminator/forthepeople/apps/fin/internal/mcpserver"
	"github.com/tahminator/forthepeople/internal/envconfig"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type Handlers struct {
	Auth           *session.AuthHandler
	Summary        *handler.SummaryHandler
	Connections    *handler.ConnectionHandler
	Accounts       *handler.AccountHandler
	Imports        *handler.TransactionImportHandler
	CardArt        *handler.CardArtHandler
	Transactions   *handler.TransactionHandler
	Subscriptions  *handler.SubscriptionHandler
	Investments    *handler.InvestmentHandler
	Notifications  *handler.NotificationHandler
	Budgets        *handler.BudgetHandler
	Categories     *handler.CustomCategoryHandler
	Push           *pushsub.Handler
	Version        *httpkit.VersionHandler
	Resources      []mcpkit.Resource
	ProviderKeys   *handler.ProviderKeysHandler
	Terms          *users.MeHandler
	AdminUsers     *handler.AdminUserHandler
	SSO            *session.SSOHandler
	Deletion       *handler.AccountDeletionHandler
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
	h.Summary.Register(authed)
	h.Connections.Register(authed)
	h.Accounts.Register(authed)
	h.Imports.Register(authed)
	h.CardArt.Register(authed)
	h.Transactions.Register(authed)
	h.Subscriptions.Register(authed)
	h.Investments.Register(authed)
	h.Notifications.Register(authed)
	h.Budgets.Register(authed)
	h.Categories.Register(authed)
	h.Push.Register(authed)
	h.ProviderKeys.Register(authed)

	admin := huma.NewGroup(authed, "/admin")
	admin.UseMiddleware(session.RequireAdmin(api))
	h.AdminUsers.Register(admin)

	mcpkit.DocumentResources(api, Resources("", envconfig.DefaultSSOURL)...)
	mcpserver.Document(api)

	mcpkit.RegisterResources(mux, h.Resources...)

	if h.MCP != nil {
		mcpkit.RegisterRoute(mux, h.MCP)
	}

	httpkit.RegisterFallbacks(mux, h.SPA)
}
