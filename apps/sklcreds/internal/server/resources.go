package server

import (
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

func Resources(publicURL, authorizationServer string) []mcpkit.Resource {
	return []mcpkit.Resource{mcpkit.MCPResource(publicURL, authorizationServer, domain.App, domain.MCPScopes())}
}
