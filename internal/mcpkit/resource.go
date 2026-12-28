package mcpkit

import (
	"encoding/json"
	"net/http"

	"github.com/tahminator/forthepeople/internal/oauth"
)

const (
	ResourceMetadataPrefix  = "/.well-known/oauth-protected-resource"
	MCPResourceMetadataPath = ResourceMetadataPrefix + "/mcp"
)

type Resource struct {
	URL                 string
	MetadataPath        string
	AuthorizationServer string
	Scopes              []oauth.Scope
	Name                string
}

func MCPResource(publicURL, authorizationServer, name string, scopes []oauth.Scope) Resource {
	return Resource{
		URL:                 publicURL + "/mcp",
		MetadataPath:        MCPResourceMetadataPath,
		AuthorizationServer: authorizationServer,
		Scopes:              scopes,
		Name:                name,
	}
}

type resourceMetadata struct {
	Resource               string   `json:"resource"`
	AuthorizationServers   []string `json:"authorization_servers"`
	ScopesSupported        []string `json:"scopes_supported"`
	BearerMethodsSupported []string `json:"bearer_methods_supported"`
	ResourceName           string   `json:"resource_name"`
}

func (r Resource) metadata(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")

	_ = json.NewEncoder(w).Encode(resourceMetadata{
		Resource:               r.URL,
		AuthorizationServers:   []string{r.AuthorizationServer},
		ScopesSupported:        oauth.Names(r.Scopes),
		BearerMethodsSupported: []string{"header"},
		ResourceName:           r.Name,
	})
}

func preflight(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, MCP-Protocol-Version")
	w.Header().Set("Access-Control-Max-Age", "86400")
	w.WriteHeader(http.StatusNoContent)
}

func RegisterResources(mux *http.ServeMux, resources ...Resource) {
	for _, resource := range resources {
		mux.HandleFunc("GET "+resource.MetadataPath, resource.metadata)
		mux.HandleFunc("OPTIONS "+resource.MetadataPath, preflight)
	}

	if len(resources) > 0 {
		mux.HandleFunc("GET "+ResourceMetadataPrefix, resources[0].metadata)
	}
}

func RegisterRoute(mux *http.ServeMux, mcp http.Handler) {
	mux.Handle("POST /mcp", mcp)
	mux.HandleFunc("OPTIONS /mcp", preflight)
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})
}
