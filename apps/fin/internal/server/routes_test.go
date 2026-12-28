package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/handler"
	"github.com/tahminator/forthepeople/apps/fin/internal/metrics"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/apps/fin/internal/server"
	"github.com/tahminator/forthepeople/apps/fin/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const indexBody = "<!doctype html><title>fin</title>"

func newDist(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(indexBody), 0o600); err != nil {
		t.Fatalf("write index.html: %v", err)
	}

	return dir
}

type fakeResolver struct {
	resolve func(ctx context.Context, token string) (users.User, error)
}

func (f fakeResolver) ResolveSession(ctx context.Context, token string) (users.User, error) {
	return f.resolve(ctx, token)
}

type fakeUsers struct {
	repository.UserRepository
}

type fakeSessions struct {
	session.Store
}

type fakeIdentity struct {
	identity.IdentityProvider
}

func (fakeIdentity) AuthCodeURL(state, _, _ string) string {
	return "https://accounts.example.com/auth?state=" + state
}

type fakeSummary struct {
	repository.SummaryRepository
}

type fakeConnections struct {
	repository.ConnectionRepository
}

type fakeAccounts struct {
	repository.AccountRepository
}

type fakeTransactions struct {
	repository.TransactionRepository
}

func (fakeUsers) List(context.Context, int, int) ([]domain.UserOverview, int, error) {
	return []domain.UserOverview{{User: users.User{ID: uuid.New(), Email: "grace@example.com"}}}, 1, nil
}

func (fakeUsers) AcceptTerms(_ context.Context, id uuid.UUID) (users.User, error) {
	return users.User{ID: id, Email: "ada@example.com", TermsAcceptedAt: &acceptedAt}, nil
}

func newRouter(t *testing.T, resolver fakeResolver) http.Handler {
	t.Helper()

	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	auth := session.NewAuthService(fakeUsers{}, fakeSessions{}, fakeIdentity{}, metrics.Noop{}, time.Hour)
	connections := service.NewConnectionService(service.ConnectionRepositories{}, nil, nil, nil, metrics.Noop{}, service.SyncCooldown{}, "", nil, nil)
	cookies := session.CookieConfig{App: domain.App}
	userService := service.NewUserService(fakeUsers{}, noLeaver{}, connections)

	server.RegisterRoutes(mux, api, server.Handlers{
		Auth:           session.NewAuthHandler(auth, cookies),
		Summary:        handler.NewSummaryHandler(fakeSummary{}),
		Connections:    handler.NewConnectionHandler(fakeConnections{}, connections),
		Accounts:       handler.NewAccountHandler(fakeAccounts{}),
		CardArt:        handler.NewCardArtHandler(service.NewCardArtService(fakeAccounts{}, nil)),
		Transactions:   handler.NewTransactionHandler(fakeTransactions{}, nil, nil),
		Notifications:  handler.NewNotificationHandler(service.NewNotificationService(fakeConnections{}, nil, nil)),
		Version:        httpkit.NewVersionHandler("1.2.3"),
		AdminUsers:     handler.NewAdminUserHandler(fakeUsers{}, userService),
		Terms:          users.NewMeHandler(userService, domain.TermsUpdatedAt),
		Deletion:       handler.NewAccountDeletionHandler(userService, cookies),
		SSO:            session.NewSSOHandler(rejectAll{}, fakeSessions{}, nil, userService, "https://auth.example.com"),
		Resources:      server.Resources("https://fin.example.com", "https://auth.example.com"),
		RequireSession: session.RequireSession(api, domain.App, resolver),
		SPA:            server.NewSPA(newDist(t)),
	})

	return mux
}

func serve(t *testing.T, router http.Handler, method, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)

	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	return rec
}

func TestRoutesSessionRequired(t *testing.T) {
	user := users.User{ID: uuid.New(), Email: "ada@example.com"}
	sessionCookie := &http.Cookie{
		Name:     session.CookieName(domain.App),
		Value:    "cookie-value",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}

	tests := []struct {
		name    string
		cookies []*http.Cookie
		resolve func(ctx context.Context, token string) (users.User, error)
		status  int
	}{
		{
			name:    "missing cookie is unauthorized",
			cookies: nil,
			resolve: func(context.Context, string) (users.User, error) {
				return users.User{}, errors.New("resolver must not be called")
			},
			status: http.StatusUnauthorized,
		},
		{
			name:    "resolved session is allowed",
			cookies: []*http.Cookie{sessionCookie},
			resolve: func(_ context.Context, token string) (users.User, error) {
				if token != sessionCookie.Value {
					return users.User{}, fmt.Errorf("token %q: %w", token, session.ErrUnauthenticated)
				}

				return user, nil
			},
			status: http.StatusOK,
		},
		{
			name:    "unauthenticated session is unauthorized",
			cookies: []*http.Cookie{sessionCookie},
			resolve: func(context.Context, string) (users.User, error) {
				return users.User{}, session.ErrUnauthenticated
			},
			status: http.StatusUnauthorized,
		},
		{
			name:    "wrapped unauthenticated session is unauthorized",
			cookies: []*http.Cookie{sessionCookie},
			resolve: func(context.Context, string) (users.User, error) {
				return users.User{}, fmt.Errorf("expired: %w", session.ErrUnauthenticated)
			},
			status: http.StatusUnauthorized,
		},
		{
			name:    "resolver failure is internal error",
			cookies: []*http.Cookie{sessionCookie},
			resolve: func(context.Context, string) (users.User, error) {
				return users.User{}, errors.New("database exploded")
			},
			status: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newRouter(t, fakeResolver{resolve: tc.resolve})

			rec := serve(t, router, http.MethodGet, "/api/me", tc.cookies...)

			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.status, rec.Body.String())
			}

			if strings.Contains(rec.Body.String(), "database exploded") {
				t.Errorf("body leaks internal error: %s", rec.Body.String())
			}

			if tc.status != http.StatusOK {
				return
			}

			var me struct {
				ID    uuid.UUID `json:"id"`
				Email string    `json:"email"`
			}

			if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
				t.Fatalf("decode %q: %v", rec.Body.String(), err)
			}

			if me.ID != user.ID || me.Email != user.Email {
				t.Errorf("me = %+v, want %+v", me, user)
			}
		})
	}
}

func TestRoutesNonAPIPaths(t *testing.T) {
	router := newRouter(t, fakeResolver{resolve: func(context.Context, string) (users.User, error) {
		return users.User{}, session.ErrUnauthenticated
	}})

	tests := []struct {
		name      string
		method    string
		path      string
		status    int
		wantIndex bool
	}{
		{name: "unknown api path is not found instead of index", method: http.MethodGet, path: "/api/unknown", status: http.StatusNotFound, wantIndex: false},
		{name: "unknown api method is not found instead of index", method: http.MethodPost, path: "/api/unknown", status: http.StatusNotFound, wantIndex: false},
		{name: "openapi document is served", method: http.MethodGet, path: "/openapi.json", status: http.StatusOK, wantIndex: false},
		{name: "client route serves index", method: http.MethodGet, path: "/transactions", status: http.StatusOK, wantIndex: true},
		{name: "root serves index", method: http.MethodGet, path: "/", status: http.StatusOK, wantIndex: true},
		{name: "google login redirects to identity provider", method: http.MethodGet, path: "/auth/google/login", status: http.StatusFound, wantIndex: false},
		{name: "version is served without a session", method: http.MethodGet, path: "/version", status: http.StatusOK, wantIndex: false},
		{name: "non-get client route is not allowed", method: http.MethodPost, path: "/transactions", status: http.StatusMethodNotAllowed, wantIndex: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, router, tc.method, tc.path)

			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.status, rec.Body.String())
			}

			if got := rec.Body.String() == indexBody; got != tc.wantIndex {
				t.Errorf("served index = %v, want %v; body %s", got, tc.wantIndex, rec.Body.String())
			}
		})
	}
}

func TestRoutesOpenAPIDocumentListsAPIPaths(t *testing.T) {
	router := newRouter(t, fakeResolver{})

	rec := serve(t, router, http.MethodGet, "/openapi.json")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var document struct {
		Paths map[string]any `json:"paths"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode openapi: %v", err)
	}

	for _, path := range []string{"/api/me", "/api/connections", "/api/accounts", "/api/transactions", "/api/notifications", "/api/summary", "/api/budgets", "/api/push/config", "/version"} {
		if _, ok := document.Paths[path]; !ok {
			t.Errorf("openapi paths missing %s", path)
		}
	}
}

var acceptedAt = domain.TermsUpdatedAt.Add(time.Hour)

func TestRoutesRequireAcceptedTerms(t *testing.T) {
	cookie := &http.Cookie{Name: session.CookieName(domain.App), Value: "cookie-value", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
	outdated := domain.TermsUpdatedAt.Add(-time.Hour)

	tests := []struct {
		name     string
		accepted *time.Time
		method   string
		path     string
		status   int
	}{
		{name: "me works before accepting", method: http.MethodGet, path: "/api/me", status: http.StatusOK},
		{name: "accepting works before accepting", method: http.MethodPut, path: "/api/me/terms", status: http.StatusOK},
		{name: "account deletion reaches its own validation before accepting", method: http.MethodDelete, path: "/api/me", status: http.StatusBadRequest},
		{name: "admin data is refused before accepting", method: http.MethodGet, path: "/api/admin/users", status: http.StatusForbidden},
		{name: "version stays public", method: http.MethodGet, path: "/version", status: http.StatusOK},
		{name: "older acceptance is refused", accepted: &outdated, method: http.MethodGet, path: "/api/admin/users", status: http.StatusForbidden},
		{name: "current acceptance is allowed", accepted: &acceptedAt, method: http.MethodGet, path: "/api/admin/users", status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newRouter(t, fakeResolver{resolve: func(context.Context, string) (users.User, error) {
				return users.User{ID: uuid.New(), Email: "ada@example.com", IsAdmin: true, TermsAcceptedAt: tt.accepted}, nil
			}})

			rec := serve(t, router, tt.method, tt.path, cookie)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body.String())
			}

			if tt.path == "/api/me/terms" && !strings.Contains(rec.Body.String(), `"termsAccepted":true`) {
				t.Errorf("body = %s, want termsAccepted true", rec.Body.String())
			}

			if tt.status == http.StatusForbidden && !strings.Contains(rec.Body.String(), session.TermsRequiredDetail(domain.App)) {
				t.Errorf("body = %s, want the terms detail", rec.Body.String())
			}
		})
	}
}

func TestRoutesAdminRequiresAdminUser(t *testing.T) {
	cookie := &http.Cookie{Name: session.CookieName(domain.App), Value: "cookie-value", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
	target := "/api/admin/users/" + uuid.New().String()

	tests := []struct {
		name    string
		isAdmin bool
		method  string
		path    string
		cookies []*http.Cookie
		status  int
	}{
		{name: "signed out", method: http.MethodGet, path: "/api/admin/users", status: http.StatusUnauthorized},
		{name: "member cannot list users", method: http.MethodGet, path: "/api/admin/users", cookies: []*http.Cookie{cookie}, status: http.StatusForbidden},
		{name: "member cannot change connection counts", method: http.MethodPut, path: target, cookies: []*http.Cookie{cookie}, status: http.StatusForbidden},
		{name: "users are removed in the sign-in service, not here", isAdmin: true, method: http.MethodDelete, path: target, cookies: []*http.Cookie{cookie}, status: http.StatusNotFound},
		{name: "admin lists users", isAdmin: true, method: http.MethodGet, path: "/api/admin/users", cookies: []*http.Cookie{cookie}, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newRouter(t, fakeResolver{resolve: func(context.Context, string) (users.User, error) {
				return users.User{ID: uuid.New(), Email: "ada@example.com", IsAdmin: tt.isAdmin, TermsAcceptedAt: &acceptedAt}, nil
			}})

			rec := serve(t, router, tt.method, tt.path, tt.cookies...)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body.String())
			}

			if tt.status == http.StatusOK && !strings.Contains(rec.Body.String(), "grace@example.com") {
				t.Errorf("body = %s, want the allowed users", rec.Body.String())
			}
		})
	}
}

func TestRoutesSignInService(t *testing.T) {
	router := newRouter(t, fakeResolver{resolve: func(context.Context, string) (users.User, error) {
		return users.User{ID: uuid.New(), Email: "ada@example.com", IsAdmin: true, TermsAcceptedAt: &acceptedAt}, nil
	}})

	if rec := serve(t, router, http.MethodGet, "/auth/admin"); rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://auth.example.com/admin" {
		t.Errorf("/auth/admin = %d to %q, want a redirect to the sign-in service", rec.Code, rec.Header().Get("Location"))
	}

	if rec := serve(t, router, http.MethodGet, "/auth/apps"); rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://auth.example.com/apps" {
		t.Errorf("/auth/apps = %d to %q, want a redirect to the sign-in service", rec.Code, rec.Header().Get("Location"))
	}

	if rec := serve(t, router, http.MethodPost, "/auth/events"); rec.Code != http.StatusUnauthorized {
		t.Errorf("/auth/events without auth's signature = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	if rec := serve(t, router, http.MethodGet, "/.well-known/oauth-authorization-server"); rec.Code != http.StatusNotFound {
		t.Errorf("authorization server metadata = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

type noLeaver struct{}

func (noLeaver) Leave(context.Context) error {
	return nil
}

type rejectAll struct{}

func (rejectAll) OpenEvent(context.Context, string, string, []byte) (identity.Event, error) {
	return identity.Event{}, identity.ErrBadEvent
}

func TestRoutesMCPResourceNamesTheSignInService(t *testing.T) {
	router := newRouter(t, fakeResolver{resolve: func(context.Context, string) (users.User, error) {
		return users.User{}, session.ErrUnauthenticated
	}})

	rec := serve(t, router, http.MethodGet, mcpkit.MCPResourceMetadataPath)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var metadata struct {
		Resource             string   `json:"resource"`
		AuthorizationServers []string `json:"authorization_servers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &metadata); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if metadata.Resource != "https://fin.example.com/mcp" || !slices.Equal(metadata.AuthorizationServers, []string{"https://auth.example.com"}) {
		t.Errorf("metadata = %+v, want auth as the only authorization server", metadata)
	}
}
