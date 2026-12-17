package oauthserver

import (
	"net/http"

	"github.com/tahminator/forthepeople/internal/httpkit"
)

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	resources := handler.service.Config().Resources
	preflightPaths := []string{tokenEndpointPath, registrationEndpointPath, revocationEndpointPath, AuthorizationServerPath}

	for _, resource := range resources {
		mux.HandleFunc("GET "+resource.MetadataPath, handler.ResourceMetadata(resource))

		preflightPaths = append(preflightPaths, resource.MetadataPath)
	}

	mux.HandleFunc("GET "+resourceMetadataPrefix, handler.ResourceMetadata(resources[0]))
	mux.HandleFunc("GET "+AuthorizationServerPath, handler.ServerMetadata)
	mux.HandleFunc("GET /.well-known/openid-configuration", handler.ServerMetadata)

	mux.HandleFunc("GET "+authorizeEndpointPath, handler.Authorize)
	mux.HandleFunc("POST "+tokenEndpointPath, handler.Token)
	mux.HandleFunc("POST "+registrationEndpointPath, handler.Register)
	mux.HandleFunc("POST "+revocationEndpointPath, handler.Revoke)

	for _, path := range preflightPaths {
		mux.HandleFunc("OPTIONS "+path, handler.Preflight)
	}
}

func RegisterMCPRoute(mux *http.ServeMux, mcp http.Handler, handler *Handler) {
	mux.Handle("POST /mcp", mcp)
	mux.Handle("OPTIONS /mcp", http.HandlerFunc(handler.Preflight))
	mux.Handle("/mcp", httpkit.MethodNotAllowed("POST"))
}
