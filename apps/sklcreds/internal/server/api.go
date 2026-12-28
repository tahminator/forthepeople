package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/handler"
	"github.com/tahminator/forthepeople/internal/envconfig"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/session"
)

func NewAPI(mux *http.ServeMux) huma.API {
	return httpkit.NewAPI(mux, domain.App, map[string]*huma.SecurityScheme{
		httpkit.CookieAuthScheme:  session.SecurityScheme(domain.App),
		mcpkit.SecuritySchemeName: mcpkit.SecurityScheme(envconfig.DefaultSSOURL, handler.ScopeDescriptions()),
	})
}
