package mcpkit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/ratelimit"
)

type TokenVerifier interface {
	VerifyAccessToken(ctx context.Context, token string) (oauth.AccessGrant, error)
}

type RateLimiter interface {
	Allow(ctx context.Context, limit ratelimit.Limit, key string) (ratelimit.Decision, error)
}

type Guard struct {
	Verifier            TokenVerifier
	Limiter             RateLimiter
	ResourceMetadataURL string
	AllowedOrigins      []string
	CallLimit           ratelimit.Limit
	Scopes              []oauth.Scope
	ReadScope           oauth.Scope
	TermsMessage        string
	TermsUpdatedAt      time.Time
	MaxRequestBytes     int64
}

const defaultMaxRequestBytes = 1 << 20

func DefaultCallLimit() ratelimit.Limit {
	return ratelimit.Limit{Scope: "mcp_grant", Max: 120, Window: time.Minute}
}

type grantKey struct{}

func NewHandler(guard Guard, newServer func(grant oauth.AccessGrant, cache *mcp.SchemaCache) *mcp.Server) http.Handler {
	cache := mcp.NewSchemaCache()

	maxRequestBytes := guard.MaxRequestBytes
	if maxRequestBytes <= 0 {
		maxRequestBytes = defaultMaxRequestBytes
	}

	streamable := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		grant, ok := r.Context().Value(grantKey{}).(oauth.AccessGrant)
		if !ok {
			return nil
		}

		return newServer(grant, cache)
	}, &mcp.StreamableHTTPOptions{
		Stateless:                  true,
		JSONResponse:               true,
		DisableLocalhostProtection: true,
		MaxRequestBodyBytes:        maxRequestBytes,
	})

	return requireBearer(guard, streamable)
}

func requireBearer(guard Guard, next http.Handler) http.Handler {
	challenge := fmt.Sprintf(`Bearer resource_metadata=%q, scope=%q`, guard.ResourceMetadataURL, strings.Join(oauth.Names(guard.Scopes), " "))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && !slices.Contains(guard.AllowedOrigins, origin) {
			http.Error(w, "cross-origin requests are not allowed", http.StatusForbidden)

			return
		}

		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Expose-Headers", "WWW-Authenticate, Mcp-Session-Id")
			w.Header().Add("Vary", "Origin")
		}

		if r.URL.Query().Has("access_token") {
			w.Header().Set("WWW-Authenticate", challenge+`, error="invalid_request"`)
			http.Error(w, "access tokens are only accepted in the Authorization header", http.StatusBadRequest)

			return
		}

		token, ok := bearerToken(r)
		if !ok {
			w.Header().Set("WWW-Authenticate", challenge)
			http.Error(w, "authorization required", http.StatusUnauthorized)

			return
		}

		grant, err := guard.Verifier.VerifyAccessToken(r.Context(), token)
		if errors.Is(err, oauth.ErrNoAccount) {
			http.Error(w, guard.TermsMessage, http.StatusForbidden)

			return
		}

		if err != nil {
			unauthorized(w, r, challenge, err)

			return
		}

		if !grant.User.AcceptedTermsSince(guard.TermsUpdatedAt) {
			http.Error(w, guard.TermsMessage, http.StatusForbidden)

			return
		}

		if !grant.Has(guard.ReadScope) {
			w.Header().Set("WWW-Authenticate", challenge+`, error="insufficient_scope"`)
			http.Error(w, "insufficient scope", http.StatusForbidden)

			return
		}

		if !allowCall(w, r, guard, grant) {
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), grantKey{}, grant)))
	})
}

func unauthorized(w http.ResponseWriter, r *http.Request, challenge string, err error) {
	if !errors.Is(err, oauth.ErrInvalidAccessToken) {
		slog.ErrorContext(r.Context(), "verify mcp access token", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return
	}

	w.Header().Set("WWW-Authenticate", challenge+`, error="invalid_token"`)
	http.Error(w, "invalid or expired access token", http.StatusUnauthorized)
}

func allowCall(w http.ResponseWriter, r *http.Request, guard Guard, grant oauth.AccessGrant) bool {
	if guard.Limiter == nil {
		return true
	}

	decision, err := guard.Limiter.Allow(r.Context(), guard.CallLimit, grant.GrantID.String())
	if err != nil {
		slog.ErrorContext(r.Context(), "mcp rate limit", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return false
	}

	if !decision.Allowed {
		w.Header().Set("Retry-After", strconv.Itoa(max(int(math.Ceil(decision.RetryAfter.Seconds())), 1)))
		http.Error(w, "too many requests", http.StatusTooManyRequests)

		return false
	}

	return true
}

func bearerToken(r *http.Request) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return "", false
	}

	return strings.TrimSpace(token), true
}
