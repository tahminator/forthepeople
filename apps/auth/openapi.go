package main

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tahminator/forthepeople/apps/auth/internal/handler"
	"github.com/tahminator/forthepeople/apps/auth/internal/server"
)

func printOpenAPI(out io.Writer) error {
	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	server.RegisterRoutes(mux, api, server.Handlers{Keys: handler.Keys(make(ed25519.PublicKey, ed25519.PublicKeySize))})

	spec, err := json.MarshalIndent(api.OpenAPI(), "", "  ")
	if err != nil {
		return fmt.Errorf("marshal openapi: %w", err)
	}

	_, err = fmt.Fprintln(out, string(spec))

	return err
}
