package server_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/server"
	"github.com/tahminator/forthepeople/internal/catalog"
)

func TestAdvertisedResourcesMatchAuthsCatalog(t *testing.T) {
	app, ok := catalog.Find(domain.App)
	if !ok {
		t.Fatalf("auth's catalog has no %s", domain.App)
	}

	advertised := server.Resources("https://sklcreds.example.com", "https://auth.example.com")
	if len(advertised) != len(app.Resources) {
		t.Fatalf("advertised %d resources, auth's catalog has %d", len(advertised), len(app.Resources))
	}

	for _, resource := range advertised {
		entry, ok := app.Resource(strings.TrimPrefix(resource.URL, "https://sklcreds.example.com"))
		if !ok || !slices.Equal(resource.Scopes, entry.Scopes) {
			t.Errorf("%s advertises %v, auth's catalog has %v", resource.URL, resource.Scopes, entry.Scopes)
		}
	}

	if !slices.Equal(domain.Scopes(), app.Scopes()) {
		t.Errorf("domain.Scopes() = %v, auth's catalog has %v", domain.Scopes(), app.Scopes())
	}
}
