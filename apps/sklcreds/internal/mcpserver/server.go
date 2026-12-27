package mcpserver

import (
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/ratelimit"
)

const (
	serverName   = "sklcreds"
	queryTimeout = 15 * time.Second
)

const instructions = `sklcreds holds one person's school login: their school email, their school password and the authenticator (TOTP) key for their school's two-step sign-in. get_credentials returns the email, the password and the current authenticator code.

- The login belongs to the person you are helping. Use it only to sign in to their school's own sites when they ask you to.
- Never repeat the password in the conversation, write it anywhere else, or send it to any other site.
- totp.remainingMs is how long the code stays valid. If it is about to run out, wait for it to pass and call get_credentials again for a fresh code instead of submitting one that is about to expire.
- If no login is saved, ask the person to save one in sklcreds first.`

type Config struct {
	ResourceMetadataURL string
	AllowedOrigins      []string
	Version             string
	CallLimit           ratelimit.Limit
}

type Deps struct {
	Verifier    mcpkit.TokenVerifier
	Credentials CredentialReader
	Limiter     mcpkit.RateLimiter
	Recorder    metrics.Recorder
	Config      Config
	Now         func() time.Time
}

func NewHandler(deps Deps) http.Handler {
	if deps.Now == nil {
		deps.Now = time.Now
	}

	guard := mcpkit.Guard{
		Verifier:            deps.Verifier,
		Limiter:             deps.Limiter,
		ResourceMetadataURL: deps.Config.ResourceMetadataURL,
		AllowedOrigins:      deps.Config.AllowedOrigins,
		CallLimit:           deps.Config.CallLimit,
		Scopes:              domain.MCPScopes(),
		ReadScope:           domain.ScopeRead,
		TermsMessage:        "accept the terms in sklcreds to continue",
		TermsUpdatedAt:      domain.TermsUpdatedAt,
	}

	return mcpkit.NewHandler(guard, func(grant oauth.AccessGrant, cache *mcp.SchemaCache) *mcp.Server {
		return newServer(deps, grant, cache)
	})
}

func newServer(deps Deps, grant oauth.AccessGrant, cache *mcp.SchemaCache) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: serverName, Title: "sklcreds", Version: deps.Config.Version}, &mcp.ServerOptions{
		Instructions: instructions,
		SchemaCache:  cache,
	})

	tools := &toolset{deps: deps, grant: grant}
	tools.register(server)

	return server
}

type toolset struct {
	deps  Deps
	grant oauth.AccessGrant
}

func (t *toolset) register(server *mcp.Server) {
	addTool(server, t, metrics.ToolGetCredentials, t.getCredentials)
}
