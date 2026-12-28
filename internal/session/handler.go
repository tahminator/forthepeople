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
	consentPage          = "consent"
	connectPage          = "connect"
)

type returnTo struct {
	page    string
	request string
}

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
	query := r.URL.Query()

	parts := []string{start.Pending.State, start.Pending.Nonce, start.Pending.Verifier}

	if request := consentRequestFrom(query.Get(connectPage)); request != "" {
		parts = append(parts, request, connectPage)
	} else if request := consentRequestFrom(query.Get(consentPage)); request != "" {
		parts = append(parts, request, consentPage)
	}

	pending := strings.Join(parts, OAuthCookieDivider)

	http.SetCookie(w, h.oauthCookie(pending, OAuthCookieMaxAge))
	http.Redirect(w, r, start.URL, http.StatusFound)
}

func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.oauthCookie("", -1))

	query := r.URL.Query()
	pending, back := h.pendingLoginFrom(r)

	sessionToken, err := h.auth.CompleteLogin(r.Context(), LoginCallback{
		Code:    query.Get("code"),
		State:   query.Get("state"),
		Error:   query.Get("error"),
		Pending: pending,
	})
	if err != nil {
		h.redirectLoginError(w, r, err, back)

		return
	}

	http.SetCookie(w, h.cookies.Cookie(sessionToken, int(h.auth.SessionTTL()/time.Second)))
	http.Redirect(w, r, afterLogin(back, ""), http.StatusSeeOther)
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

func (h *AuthHandler) redirectLoginError(w http.ResponseWriter, r *http.Request, err error, back returnTo) {
	reason := "failed"

	if errors.Is(err, errs.ErrNotAllowed) {
		reason = "not_allowed"
	}

	slog.WarnContext(r.Context(), "login failed", "reason", reason, "err", err)

	if back.request != "" {
		http.Redirect(w, r, afterLogin(back, reason), http.StatusSeeOther)

		return
	}

	http.Redirect(w, r, "/login?"+url.Values{"error": {reason}}.Encode(), http.StatusSeeOther)
}

func afterLogin(back returnTo, loginError string) string {
	if back.request == "" {
		return "/"
	}

	values := url.Values{"request": {back.request}}

	if loginError != "" {
		values.Set("error", loginError)
	}

	return "/" + back.page + "?" + values.Encode()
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

func (h *AuthHandler) pendingLoginFrom(r *http.Request) (PendingLogin, returnTo) {
	cookie, err := r.Cookie(h.cookies.App + "_oauth")
	if err != nil {
		return PendingLogin{}, returnTo{}
	}

	parts := strings.Split(cookie.Value, OAuthCookieDivider)

	if len(parts) != 3 && len(parts) != 5 {
		return PendingLogin{}, returnTo{}
	}

	pending := PendingLogin{State: parts[0], Nonce: parts[1], Verifier: parts[2]}

	if len(parts) == 3 || (parts[4] != consentPage && parts[4] != connectPage) {
		return pending, returnTo{}
	}

	return pending, returnTo{page: parts[4], request: consentRequestFrom(parts[3])}
}
