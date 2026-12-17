package httpkit

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

const (
	apiVersion       = "1.0.0"
	CookieAuthScheme = "cookieAuth"
)

var CookieAuth = []map[string][]string{{CookieAuthScheme: {}}}

func NewAPI(mux *http.ServeMux, app string, schemes map[string]*huma.SecurityScheme) huma.API {
	config := huma.DefaultConfig(app, apiVersion)
	config.OpenAPIPath = "/openapi"
	config.DocsPath = "/swagger"
	config.DocsRenderer = huma.DocsRendererSwaggerUI
	config.CreateHooks = nil
	config.Components.SecuritySchemes = schemes

	return humago.New(mux, config)
}
