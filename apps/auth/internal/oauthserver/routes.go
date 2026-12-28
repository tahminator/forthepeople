package oauthserver

import "net/http"

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	preflightPaths := []string{TokenEndpointPath, registrationEndpointPath, revocationEndpointPath, AuthorizationServerPath}

	mux.HandleFunc("GET "+AuthorizationServerPath, handler.ServerMetadata)
	mux.HandleFunc("GET /.well-known/openid-configuration", handler.ServerMetadata)

	mux.HandleFunc("GET "+AuthorizeEndpointPath, handler.Authorize)
	mux.HandleFunc("POST "+TokenEndpointPath, handler.Token)
	mux.HandleFunc("POST "+registrationEndpointPath, handler.Register)
	mux.HandleFunc("POST "+revocationEndpointPath, handler.Revoke)

	for _, path := range preflightPaths {
		mux.HandleFunc("OPTIONS "+path, handler.Preflight)
	}
}
