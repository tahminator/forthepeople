package session

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

const (
	oauthCookiePath    = "/auth/google/callback"
	OAuthCookieMaxAge  = 600
	OAuthCookieDivider = "."

	consentRequestLength = 43
)

type CookieConfig struct {
	App    string
	Domain string
	Secure bool
}

func CookieName(app string) string {
	return app + "_session"
}

func (c CookieConfig) SessionName() string {
	return CookieName(c.App)
}

type AuthHandler struct {
	auth    *AuthService
	cookies CookieConfig
}

func NewAuthHandler(auth *AuthService, cookies CookieConfig) *AuthHandler {
	return &AuthHandler{auth: auth, cookies: cookies}
}

func (h *AuthHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:   "logout",
		Method:        http.MethodPost,
		Path:          "/auth/logout",
		Summary:       "End the current session",
		Tags:          []string{"auth"},
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.logout)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	start := h.auth.BeginLogin()
	consent := consentRequestFrom(r.URL.Query().Get("consent"))

	parts := []string{start.Pending.State, start.Pending.Nonce, start.Pending.Verifier}

	if consent != "" {
		parts = append(parts, consent)
	}

	pending := strings.Join(parts, OAuthCookieDivider)

	http.SetCookie(w, h.oauthCookie(pending, OAuthCookieMaxAge))
	http.Redirect(w, r, start.URL, http.StatusFound)
}

func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.oauthCookie("", -1))

	query := r.URL.Query()
	pending, consent := h.pendingLoginFrom(r)

	sessionToken, err := h.auth.CompleteLogin(r.Context(), LoginCallback{
		Code:    query.Get("code"),
		State:   query.Get("state"),
		Error:   query.Get("error"),
		Pending: pending,
	})
	if err != nil {
		h.redirectLoginError(w, r, err, consent)

		return
	}

	http.SetCookie(w, h.cookies.Cookie(sessionToken, int(h.auth.SessionTTL()/time.Second)))
	http.Redirect(w, r, afterLogin(consent, ""), http.StatusSeeOther)
}

type LogoutOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

func (h *AuthHandler) logout(ctx context.Context, _ *struct{}) (*LogoutOutput, error) {
	if err := h.auth.Logout(ctx, tokenFrom(ctx)); err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &LogoutOutput{SetCookie: *h.cookies.Cleared()}, nil
}

func (h *AuthHandler) redirectLoginError(w http.ResponseWriter, r *http.Request, err error, consent string) {
	reason := "failed"

	if errors.Is(err, errs.ErrNotAllowed) {
		reason = "not_allowed"
	}

	slog.WarnContext(r.Context(), "login failed", "reason", reason, "err", err)

	if consent != "" {
		http.Redirect(w, r, afterLogin(consent, reason), http.StatusSeeOther)

		return
	}

	http.Redirect(w, r, "/login?"+url.Values{"error": {reason}}.Encode(), http.StatusSeeOther)
}

func afterLogin(consent, loginError string) string {
	if consent == "" {
		return "/"
	}

	values := url.Values{"request": {consent}}

	if loginError != "" {
		values.Set("error", loginError)
	}

	return "/consent?" + values.Encode()
}

func consentRequestFrom(raw string) string {
	if len(raw) != consentRequestLength {
		return ""
	}

	for _, r := range raw {
		valid := r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_'
		if !valid {
			return ""
		}
	}

	return raw
}

func (c CookieConfig) Cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     c.SessionName(),
		Value:    value,
		Path:     "/",
		Domain:   c.Domain,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: http.SameSiteStrictMode,
	}
}

func (c CookieConfig) Cleared() *http.Cookie {
	return c.Cookie("", -1)
}

func (h *AuthHandler) oauthCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     h.cookies.App + "_oauth",
		Value:    value,
		Path:     oauthCookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func (h *AuthHandler) pendingLoginFrom(r *http.Request) (PendingLogin, string) {
	cookie, err := r.Cookie(h.cookies.App + "_oauth")
	if err != nil {
		return PendingLogin{}, ""
	}

	parts := strings.Split(cookie.Value, OAuthCookieDivider)

	if len(parts) != 3 && len(parts) != 4 {
		return PendingLogin{}, ""
	}

	pending := PendingLogin{State: parts[0], Nonce: parts[1], Verifier: parts[2]}

	if len(parts) == 3 {
		return pending, ""
	}

	return pending, consentRequestFrom(parts[3])
}
