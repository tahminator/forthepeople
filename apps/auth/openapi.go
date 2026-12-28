package main

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/handler"
	"github.com/tahminator/forthepeople/apps/auth/internal/oauthserver"
	"github.com/tahminator/forthepeople/apps/auth/internal/server"
	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/envconfig"
)

func printOpenAPI(out io.Writer) error {
	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	clients := domain.DocumentedClients()
	oauthService := oauthserver.NewService(oauthserver.Config{
		App:         domain.App,
		Scopes:      clients.Scopes(),
		Issuer:      envconfig.DefaultSSOURL,
		ConsentPath: domain.ConnectPath,
		Resources:   service.OAuthResources(clients),
	}, oauthserver.Repositories{}, oauthserver.Dependencies{})

	server.RegisterRoutes(mux, api, server.Handlers{
		Keys:  handler.Keys(make(ed25519.PublicKey, ed25519.PublicKeySize)),
		OAuth: oauthserver.NewHandler(oauthService, nil),
	})

	spec, err := json.MarshalIndent(api.OpenAPI(), "", "  ")
	if err != nil {
		return fmt.Errorf("marshal openapi: %w", err)
	}

	_, err = fmt.Fprintln(out, string(spec))

	return err
}
