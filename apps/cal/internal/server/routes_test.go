package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/handler"
	"github.com/tahminator/forthepeople/apps/cal/internal/identity"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/apps/cal/internal/server"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

type fakeResolver struct {
	resolve func(ctx context.Context, token string) (domain.User, error)
}

func (f fakeResolver) ResolveSession(ctx context.Context, token string) (domain.User, error) {
	return f.resolve(ctx, token)
}

type fakeUsers struct {
	repository.UserRepository
}

type fakeSessions struct {
	repository.SessionRepository
}

type fakeIdentity struct {
	identity.IdentityProvider
}

func (fakeIdentity) AuthCodeURL(state, _, _ string) string {
	return "https://accounts.example.com/auth?state=" + state
}

func (fakeUsers) List(context.Context, int, int) ([]domain.User, int, error) {
	return []domain.User{{ID: uuid.New(), Email: "grace@example.com"}}, 1, nil
}

func (fakeUsers) AcceptTerms(_ context.Context, id uuid.UUID) (domain.User, error) {
	return domain.User{ID: id, Email: "ada@example.com", TermsAcceptedAt: &acceptedAt}, nil
}

func newRouter(t *testing.T, resolver fakeResolver) http.Handler {
	t.Helper()

	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	auth := service.NewAuthService(fakeUsers{}, fakeSessions{}, fakeIdentity{}, metrics.Noop{}, time.Hour)
	users := service.NewUserService(fakeUsers{}, noRevoker{})

	server.RegisterRoutes(mux, api, server.Handlers{
		Auth:           handler.NewAuthHandler(auth, handler.CookieConfig{}),
		Version:        handler.NewVersionHandler("1.2.3"),
		AdminUsers:     handler.NewAdminUserHandler(fakeUsers{}, users),
		Terms:          handler.NewTermsHandler(users),
		Deletion:       handler.NewAccountDeletionHandler(users, handler.CookieConfig{}),
		RequireSession: server.RequireSession(api, resolver),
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
	user := domain.User{ID: uuid.New(), Email: "ada@example.com"}
	sessionCookie := &http.Cookie{
		Name:     handler.SessionCookie,
		Value:    "cookie-value",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}

	tests := []struct {
		name    string
		cookies []*http.Cookie
		resolve func(ctx context.Context, token string) (domain.User, error)
		status  int
	}{
		{
			name:    "missing cookie is unauthorized",
			cookies: nil,
			resolve: func(context.Context, string) (domain.User, error) {
				return domain.User{}, errors.New("resolver must not be called")
			},
			status: http.StatusUnauthorized,
		},
		{
			name:    "resolved session is allowed",
			cookies: []*http.Cookie{sessionCookie},
			resolve: func(_ context.Context, token string) (domain.User, error) {
				if token != sessionCookie.Value {
					return domain.User{}, fmt.Errorf("token %q: %w", token, service.ErrUnauthenticated)
				}

				return user, nil
			},
			status: http.StatusOK,
		},
		{
			name:    "unauthenticated session is unauthorized",
			cookies: []*http.Cookie{sessionCookie},
			resolve: func(context.Context, string) (domain.User, error) {
				return domain.User{}, service.ErrUnauthenticated
			},
			status: http.StatusUnauthorized,
		},
		{
			name:    "wrapped unauthenticated session is unauthorized",
			cookies: []*http.Cookie{sessionCookie},
			resolve: func(context.Context, string) (domain.User, error) {
				return domain.User{}, fmt.Errorf("expired: %w", service.ErrUnauthenticated)
			},
			status: http.StatusUnauthorized,
		},
		{
			name:    "resolver failure is internal error",
			cookies: []*http.Cookie{sessionCookie},
			resolve: func(context.Context, string) (domain.User, error) {
				return domain.User{}, errors.New("database exploded")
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

			var me handler.User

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
	router := newRouter(t, fakeResolver{resolve: func(context.Context, string) (domain.User, error) {
		return domain.User{}, service.ErrUnauthenticated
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

	for _, path := range []string{
		"/api/me",
		"/api/me/terms",
		"/api/admin/users",
		"/api/accounts",
		"/api/calendars",
		"/api/events",
		"/api/events/search",
		"/api/drafts",
		"/api/contacts",
		"/api/sync",
		"/api/embeds",
		"/api/embed/event",
		"/api/embed/event/rsvp",
		"/version",
	} {
		if _, ok := document.Paths[path]; !ok {
			t.Errorf("openapi paths missing %s", path)
		}
	}
}

func TestRoutesEmbedPageDisabledByDefaultAndAllowedWhenConfigured(t *testing.T) {
	disabled := newRouter(t, fakeResolver{})
	rec := serve(t, disabled, http.MethodGet, "/embed/event")

	if rec.Code != http.StatusNotFound {
		t.Errorf("disabled embed page status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	if strings.Contains(rec.Body.String(), indexBody) {
		t.Error("disabled embed page fell back to SPA index")
	}

	dist := newDist(t)
	mux := http.NewServeMux()
	api := server.NewAPI(mux)
	server.RegisterRoutes(mux, api, server.Handlers{
		Auth:           handler.NewAuthHandler(service.NewAuthService(fakeUsers{}, fakeSessions{}, fakeIdentity{}, metrics.Noop{}, time.Hour), handler.CookieConfig{}),
		Version:        handler.NewVersionHandler("1.2.3"),
		RequireSession: server.RequireSession(api, fakeResolver{}),
		SPA:            server.NewSPA(dist),
		EmbedPage:      server.NewEmbedPage(dist, []string{"https://eml.example.com"}),
	})

	enabledRec := serve(t, mux, http.MethodGet, "/embed/event")
	if enabledRec.Code != http.StatusOK || enabledRec.Body.String() != embedBody {
		t.Errorf("enabled embed page = %d %q, want 200 %q", enabledRec.Code, enabledRec.Body.String(), embedBody)
	}

	if got := enabledRec.Header().Get("Content-Security-Policy"); got != "frame-ancestors https://eml.example.com" {
		t.Errorf("CSP = %q", got)
	}
}

func TestRoutesLoginSetsPendingCookie(t *testing.T) {
	router := newRouter(t, fakeResolver{})

	rec := serve(t, router, http.MethodGet, "/auth/google/login")

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}

	if location := rec.Header().Get("Location"); !strings.HasPrefix(location, "https://accounts.example.com/auth?state=") {
		t.Errorf("Location = %q, want identity provider URL", location)
	}

	cookie, err := http.ParseSetCookie(rec.Header().Get("Set-Cookie"))
	if err != nil {
		t.Fatalf("parse Set-Cookie %q: %v", rec.Header().Get("Set-Cookie"), err)
	}

	if cookie.Name != "cal_oauth" || len(strings.Split(cookie.Value, ".")) != 3 {
		t.Errorf("cookie = %+v, want cal_oauth with state.nonce.verifier", cookie)
	}
}

func TestRoutesLoginCarriesOnlyValidConsentRequests(t *testing.T) {
	router := newRouter(t, fakeResolver{})
	valid := strings.Repeat("a", 43)

	tests := []struct {
		query string
		parts int
	}{
		{query: "?consent=" + valid, parts: 4},
		{query: "?consent=https://evil.example.com", parts: 3},
		{query: "?consent=" + strings.Repeat("a", 42), parts: 3},
		{query: "?consent=" + strings.Repeat("$", 43), parts: 3},
	}

	for _, tt := range tests {
		rec := serve(t, router, http.MethodGet, "/auth/google/login"+tt.query)

		cookie, err := http.ParseSetCookie(rec.Header().Get("Set-Cookie"))
		if err != nil {
			t.Fatalf("parse Set-Cookie: %v", err)
		}

		parts := strings.Split(cookie.Value, ".")
		if len(parts) != tt.parts {
			t.Errorf("%s: cookie has %d parts, want %d", tt.query, len(parts), tt.parts)
		}

		if tt.parts == 4 && parts[3] != valid {
			t.Errorf("%s: consent part = %q", tt.query, parts[3])
		}
	}
}

var acceptedAt = domain.TermsUpdatedAt.Add(time.Hour)

func TestRoutesRequireAcceptedTerms(t *testing.T) {
	cookie := &http.Cookie{Name: handler.SessionCookie, Value: "cookie-value", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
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
			router := newRouter(t, fakeResolver{resolve: func(context.Context, string) (domain.User, error) {
				return domain.User{ID: uuid.New(), Email: "ada@example.com", IsAdmin: true, TermsAcceptedAt: tt.accepted}, nil
			}})

			rec := serve(t, router, tt.method, tt.path, cookie)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body.String())
			}

			if tt.path == "/api/me/terms" && !strings.Contains(rec.Body.String(), `"termsAccepted":true`) {
				t.Errorf("body = %s, want termsAccepted true", rec.Body.String())
			}

			if tt.status == http.StatusForbidden && !strings.Contains(rec.Body.String(), server.TermsRequiredDetail) {
				t.Errorf("body = %s, want the terms detail", rec.Body.String())
			}
		})
	}
}

func TestRoutesAdminRequiresAdminUser(t *testing.T) {
	cookie := &http.Cookie{Name: handler.SessionCookie, Value: "cookie-value", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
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
		{name: "member cannot delete users", method: http.MethodDelete, path: target, cookies: []*http.Cookie{cookie}, status: http.StatusForbidden},
		{name: "admin lists users", isAdmin: true, method: http.MethodGet, path: "/api/admin/users", cookies: []*http.Cookie{cookie}, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newRouter(t, fakeResolver{resolve: func(context.Context, string) (domain.User, error) {
				return domain.User{ID: uuid.New(), Email: "ada@example.com", IsAdmin: tt.isAdmin, TermsAcceptedAt: &acceptedAt}, nil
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

type noRevoker struct{}

func (noRevoker) RevokeAll(context.Context, uuid.UUID) error {
	return nil
}

func TestRoutesMCPAndOAuthPathsNeverFallThroughToTheSPA(t *testing.T) {
	router := newRouter(t, fakeResolver{})

	for _, path := range []string{"/oauth/unknown", "/.well-known/unknown", "/oauth/token"} {
		rec := serve(t, router, http.MethodGet, path)

		if strings.Contains(rec.Body.String(), "<html") {
			t.Errorf("%s served the SPA", path)
		}
	}
}
