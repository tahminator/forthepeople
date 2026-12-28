package server_test

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/handler"
	"github.com/tahminator/forthepeople/apps/auth/internal/kube"
	"github.com/tahminator/forthepeople/apps/auth/internal/metrics"
	"github.com/tahminator/forthepeople/apps/auth/internal/oauthserver"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
	"github.com/tahminator/forthepeople/apps/auth/internal/server"
	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const indexBody = "<!doctype html><title>auth</title>"

var (
	admin   = users.User{ID: uuid.New(), Email: "root@example.com", IsAdmin: true}
	plain   = users.User{ID: uuid.New(), Email: "ada@example.com"}
	clients = domain.Clients{{ID: "cal", URL: "https://cal.example.com", ServiceAccount: "system:serviceaccount:production:cal"}}
)

type fakeMembers struct {
	repository.MemberRepository
}

func (fakeMembers) Find(_ context.Context, id uuid.UUID) (domain.Member, error) {
	switch id {
	case admin.ID:
		return domain.Member{User: admin}, nil
	case plain.ID:
		return domain.Member{User: plain, Access: []domain.Access{{App: "cal"}}}, nil
	}

	return domain.Member{}, errs.ErrNotFound
}

func (fakeMembers) List(context.Context, []string, int, int) ([]domain.Member, int, error) {
	return []domain.Member{{User: plain, Access: []domain.Access{{App: "cal"}}}}, 1, nil
}

type fakeAuthorizations struct {
	repository.AuthorizationRepository
}

func (fakeAuthorizations) FindPending(context.Context, []byte) (domain.Authorization, error) {
	return domain.Authorization{}, errs.ErrNotFound
}

type fakeSessions struct {
	service.SessionStore
}

func (fakeSessions) FindValidByTokenHash(context.Context, []byte) (session.Session, error) {
	return session.Session{}, errs.ErrNotFound
}

type allowAll struct{}

func (allowAll) Allow(context.Context, ratelimit.Limit, string) (ratelimit.Decision, error) {
	return ratelimit.Decision{Allowed: true}, nil
}

type fakeIdentity struct {
	identity.IdentityProvider
}

func (fakeIdentity) AuthCodeURL(state, _, _ string) string {
	return "https://accounts.example.com/auth?state=" + state
}

type resolver struct {
	user *users.User
}

func (r resolver) ResolveSession(context.Context, string) (users.User, error) {
	if r.user == nil {
		return users.User{}, session.ErrUnauthenticated
	}

	return *r.user, nil
}

func newRouter(t *testing.T, signedIn *users.User) http.Handler {
	t.Helper()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(indexBody), 0o600); err != nil {
		t.Fatalf("write index: %v", err)
	}

	mux := http.NewServeMux()
	api := server.NewAPI(mux)
	access := service.NewAccessService(fakeMembers{}, nil, nil, clients)
	sso := service.NewSSOService(service.SSODeps{
		Clients:        clients,
		Issuer:         "https://auth.example.com",
		Members:        fakeMembers{},
		Authorizations: fakeAuthorizations{},
		Sessions:       fakeSessions{},
		Access:         access,
	})
	cookies := session.CookieConfig{App: domain.App}
	oauthService := oauthserver.NewService(oauthserver.Config{
		App:         domain.App,
		Scopes:      clients.Scopes(),
		Issuer:      "https://auth.example.com",
		ConsentPath: domain.ConnectPath,
		Resources:   service.OAuthResources(clients),
	}, oauthserver.Repositories{}, oauthserver.Dependencies{})

	server.RegisterRoutes(mux, api, server.Handlers{
		Auth:           session.NewAuthHandler(session.NewAuthService(nil, nil, fakeIdentity{}, metrics.Noop{}, time.Hour), cookies),
		SSO:            handler.NewSSOHandler(sso, allowAll{}),
		Requests:       handler.NewRequestHandler(sso),
		Me:             handler.NewMeHandler(access, sso, cookies.Cleared),
		Admin:          handler.NewAdminHandler(access),
		Version:        httpkit.NewVersionHandler("1.0.0"),
		Keys:           handler.Keys(make(ed25519.PublicKey, ed25519.PublicKeySize)),
		OAuth:          oauthserver.NewHandler(oauthService, allowAll{}),
		OAuthConsent:   oauthserver.NewConsentHandler(oauthService),
		RequireSession: session.RequireSession(api, domain.App, resolver{user: signedIn}),
		SPA:            httpkit.NewSPA(dir, httpkit.SPAOptions{}),
	})

	return mux
}

func serve(t *testing.T, router http.Handler, method, target, contentType string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	req.AddCookie(&http.Cookie{Name: session.CookieName(domain.App), Value: "cookie", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

func TestRoutes(t *testing.T) {
	request := strings.Repeat("a", 43)
	tests := []struct {
		name      string
		user      *users.User
		method    string
		target    string
		status    int
		wantIndex bool
		contains  string
	}{
		{name: "me needs a session", method: http.MethodGet, target: "/api/me", status: http.StatusUnauthorized},
		{name: "me lists the apps", user: &plain, method: http.MethodGet, target: "/api/me", status: http.StatusOK, contains: `"apps":[{"app":"cal","url":"https://cal.example.com","isAdmin":false}]`},
		{name: "people who manage nothing cannot list people", user: &plain, method: http.MethodGet, target: "/api/admin/users", status: http.StatusForbidden},
		{name: "global admins list people", user: &admin, method: http.MethodGet, target: "/api/admin/users", status: http.StatusOK, contains: `"access":[{"app":"cal","isAdmin":false}]`},
		{name: "a pending request needs no session", method: http.MethodGet, target: "/api/sso/requests/" + request, status: http.StatusNotFound},
		{name: "continuing needs a session", method: http.MethodPost, target: "/api/sso/requests/" + request + "/continue", status: http.StatusUnauthorized},
		{name: "google login redirects", method: http.MethodGet, target: "/auth/google/login", status: http.StatusFound},
		{name: "an unknown app gets an error page", method: http.MethodGet, target: "/sso/authorize?client_id=evil", status: http.StatusUnauthorized, contains: "Can’t sign in"},
		{name: "token needs a form", method: http.MethodPost, target: "/sso/token", status: http.StatusBadRequest, contains: "invalid_request"},
		{name: "an unknown sso path is not the app", method: http.MethodGet, target: "/sso/nope", status: http.StatusNotFound},
		{name: "the admin page is the app", method: http.MethodGet, target: "/admin", status: http.StatusOK, wantIndex: true},
		{name: "version is public", method: http.MethodGet, target: "/version", status: http.StatusOK},
		{name: "the signing key is published", method: http.MethodGet, target: "/.well-known/jwks.json", status: http.StatusOK, contains: `"crv":"Ed25519"`},
		{name: "auth is the MCP authorization server", method: http.MethodGet, target: "/.well-known/oauth-authorization-server", status: http.StatusOK, contains: `"authorization_endpoint":"https://auth.example.com/oauth/authorize"`},
		{name: "it offers every app's scopes", method: http.MethodGet, target: "/.well-known/oauth-authorization-server", status: http.StatusOK, contains: `"cal:read","cal:draft","cal:write","cal:embed"`},
		{name: "connected apps need a session", method: http.MethodGet, target: "/api/oauth/grants", status: http.StatusUnauthorized},
		{name: "the consent page is the app", method: http.MethodGet, target: domain.ConnectPath + "?request=" + request, status: http.StatusOK, wantIndex: true},
		{name: "auth serves no protected resource", method: http.MethodGet, target: "/.well-known/oauth-protected-resource/mcp", status: http.StatusNotFound},
		{name: "app secrets are not on the public listener", method: http.MethodGet, target: "/internal/app-config", status: http.StatusOK, wantIndex: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newRouter(t, tt.user), tt.method, tt.target, "")
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body.String())
			}

			if got := rec.Body.String() == indexBody; got != tt.wantIndex {
				t.Errorf("served index = %t, want %t", got, tt.wantIndex)
			}

			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body = %s, want it to contain %s", rec.Body.String(), tt.contains)
			}
		})
	}
}

func TestAuthorizeErrorPageCannotBeFramed(t *testing.T) {
	rec := serve(t, newRouter(t, nil), http.MethodGet, "/sso/authorize?client_id=cal&redirect_uri="+url.QueryEscape("https://evil.example.com/"), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	if rec.Header().Get("Location") != "" {
		t.Errorf("Location = %q, want no redirect", rec.Header().Get("Location"))
	}

	if rec.Header().Get("X-Frame-Options") != "DENY" || rec.Header().Get("Content-Security-Policy") != "frame-ancestors 'none'" {
		t.Errorf("headers = %v, want framing denied", rec.Header())
	}
}

func TestTokenRejectsAnUnknownClient(t *testing.T) {
	rec := serve(t, newRouter(t, nil), http.MethodPost, "/sso/token?client_id=evil", "application/x-www-form-urlencoded")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error != "invalid_client" {
		t.Errorf("body = %s, want invalid_client", rec.Body.String())
	}
}

func TestInternalAppSecrets(t *testing.T) {
	sealer, err := encryption.New([]byte("auth-auth-auth-auth-auth-auth-au"))
	if err != nil {
		t.Fatalf("cipher: %v", err)
	}

	keys := service.NewAppKeyService(service.AppKeyDeps{
		Keys:     &memoryKeys{byApp: map[string]domain.AppKey{}},
		Sealer:   sealer,
		Reviewer: kube.NewReviewer(nil, "production", true),
		Clients:  clients,
	})
	if _, err := keys.Generate(t.Context(), "cal"); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	mux := server.NewInternalMux(handler.NewAppSecretsHandler(keys))

	tests := []struct {
		name   string
		auth   string
		status int
	}{
		{name: "the app's own identity gets its key", auth: "Bearer dev:cal", status: http.StatusOK},
		{name: "an unregistered service account is refused", auth: "Bearer dev:mallory", status: http.StatusForbidden},
		{name: "no identity is refused", status: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, server.AppConfigPath, nil)
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}

			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body.String())
			}

			if tt.status == http.StatusOK && (!strings.Contains(rec.Body.String(), `"app":"cal"`) || rec.Header().Get("Cache-Control") != "no-store") {
				t.Errorf("body = %s, headers %v", rec.Body.String(), rec.Header())
			}
		})
	}
}

type memoryKeys struct {
	byApp map[string]domain.AppKey
}

func (m *memoryKeys) Find(_ context.Context, app string) (domain.AppKey, error) {
	key, ok := m.byApp[app]
	if !ok {
		return domain.AppKey{}, errs.ErrNotFound
	}

	return key, nil
}

func (m *memoryKeys) Create(_ context.Context, key domain.AppKey) error {
	m.byApp[key.App] = key

	return nil
}
