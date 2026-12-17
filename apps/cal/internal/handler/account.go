package handler

import (
	"context"
	"errors"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const googleCallbackStyle = `:root{color-scheme:light dark;background:#f2f2f7;color:#000}` +
	`@media (prefers-color-scheme:dark){:root{background:#000;color:#fff}}` +
	`body{margin:0;min-height:100dvh;display:grid;place-items:center;font:17px -apple-system,BlinkMacSystemFont,system-ui,sans-serif}` +
	`main{text-align:center}p{margin:0 0 12px;opacity:.6}` +
	`a{color:#007aff;text-decoration:none;opacity:0;animation:reveal 0s 4s forwards}` +
	`@keyframes reveal{to{opacity:1}}`

const (
	accountOAuthCookie     = "cal_account_oauth"
	accountOAuthCookiePath = "/accounts/google/"
	accountSessionCookie   = "cal_account_session"
	accountSessionPath     = "/accounts/google/finish"
	googleFinishPath       = "/accounts/google/finish"
	addAccountPath         = "/settings/accounts/new"
)

type SessionResolver interface {
	ResolveSession(ctx context.Context, token string) (users.User, error)
}

type AccountHandler struct {
	accounts *service.AccountService
	sessions SessionResolver
	cookies  session.CookieConfig
	finishes *googleFinishes
}

func NewAccountHandler(accounts *service.AccountService, sessions SessionResolver, cookies session.CookieConfig) *AccountHandler {
	return &AccountHandler{
		accounts: accounts,
		sessions: sessions,
		cookies:  cookies,
		finishes: newGoogleFinishes(time.Now, googleFinishReplayTTL),
	}
}

func (h *AccountHandler) Register(api huma.API) {
	tags := []string{"accounts"}

	huma.Register(api, huma.Operation{
		OperationID: "list-accounts",
		Method:      http.MethodGet,
		Path:        "/accounts",
		Summary:     "The signed-in user's Google accounts in display order",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "update-account",
		Method:      http.MethodPatch,
		Path:        "/accounts/{accountId}",
		Summary:     "Rename, recolor, reorder, toggle notifications or make an account the default",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "remove-account",
		Method:        http.MethodDelete,
		Path:          "/accounts/{accountId}",
		Summary:       "Remove an account from cal; events stay in Google Calendar",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *AccountHandler) list(ctx context.Context, _ *struct{}) (*AccountListOutput, error) {
	accounts, err := h.accounts.List(ctx, users.Current(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	items := make([]Account, 0, len(accounts))
	for _, account := range accounts {
		items = append(items, newAccount(account))
	}

	return &AccountListOutput{Body: AccountList{Items: items, Limit: domain.AccountLimit}}, nil
}

func (h *AccountHandler) update(ctx context.Context, input *UpdateAccountInput) (*AccountOutput, error) {
	id, err := httpkit.ParseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	patch := service.AccountPatch{
		DisplayName: input.Body.DisplayName,
		Position:    input.Body.Position,
		Notify:      input.Body.Notify,
		Default:     input.Body.IsDefault != nil && *input.Body.IsDefault,
	}

	if input.Body.Color != nil {
		patch.Color = new(domain.AccountColor(*input.Body.Color))
	}

	account, err := h.accounts.Update(ctx, users.Current(ctx), id, patch)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &AccountOutput{Body: newAccount(account)}, nil
}

func (h *AccountHandler) remove(ctx context.Context, input *AccountPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	if err := h.accounts.Remove(ctx, users.Current(ctx), id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *AccountHandler) GoogleStart(w http.ResponseWriter, r *http.Request) {
	user, sessionToken, ok := h.user(w, r)
	if !ok {
		return
	}

	var reconnect *uuid.UUID

	if raw := r.URL.Query().Get("account"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			redirectAddAccount(w, r, "failed")

			return
		}

		reconnect = &id
	}

	start, err := h.accounts.StartGoogle(r.Context(), user, reconnect, r.URL.Query().Get("email"))
	if err != nil {
		redirectAddAccount(w, r, googleFailureReason(r.Context(), err))

		return
	}

	pending := strings.Join([]string{start.Pending.State, start.Pending.Nonce, start.Pending.Verifier}, session.OAuthCookieDivider)

	http.SetCookie(w, h.oauthCookie(pending, session.OAuthCookieMaxAge))
	http.SetCookie(w, h.sessionHandoffCookie(sessionToken, session.OAuthCookieMaxAge))
	http.Redirect(w, r, start.URL, http.StatusFound)
}

func (h *AccountHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	forward := url.Values{}

	for _, key := range []string{"code", "state", "error"} {
		if value := query.Get(key); value != "" {
			forward.Set(key, value)
		}
	}

	next := googleFinishPath + "?" + forward.Encode()
	href := html.EscapeString(next)
	script := strings.ReplaceAll(strconv.Quote(next), "<", `\u003c`)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	w.WriteHeader(http.StatusOK)

	_, _ = io.WriteString(w, `<!doctype html><html lang="en"><meta charset="utf-8">`+
		`<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">`+
		`<meta name="color-scheme" content="light dark">`+
		`<meta name="theme-color" media="(prefers-color-scheme: light)" content="#f2f2f7">`+
		`<meta name="theme-color" media="(prefers-color-scheme: dark)" content="#000">`+
		`<title>Adding account</title><style>`+googleCallbackStyle+`</style>`+
		`<script>location.replace(`+script+`)</script>`+
		`<noscript><meta http-equiv="refresh" content="0;url=`+href+`"></noscript>`+
		`<main><p>Adding your Google account…</p><a href="`+href+`">Continue</a></main></html>`)
}

func (h *AccountHandler) GoogleFinish(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.oauthCookie("", -1))
	http.SetCookie(w, h.sessionHandoffCookie("", -1))

	user, ok := h.finishUser(w, r)
	if !ok {
		return
	}

	key := user.ID.String() + session.OAuthCookieDivider + r.URL.Query().Get("state")
	pending := pendingAccountFrom(r)

	location, ok := h.finishes.do(r.Context(), key, func(ctx context.Context) string {
		return h.finishGoogle(ctx, user, r.URL.Query(), pending)
	})
	if !ok {
		return
	}

	http.Redirect(w, r, location, http.StatusSeeOther)
}

func (h *AccountHandler) finishGoogle(ctx context.Context, user users.User, query url.Values, pending session.PendingLogin) string {
	switch query.Get("error") {
	case "":
	case "access_denied":
		return addAccountError("denied")
	case "admin_policy_enforced":
		return addAccountError("admin_policy")
	default:
		return addAccountError("failed")
	}

	account, err := h.accounts.FinishGoogle(ctx, user, service.GoogleAccountCallback{
		Code:    query.Get("code"),
		State:   query.Get("state"),
		Pending: pending,
	})
	if err != nil {
		return addAccountError(googleFailureReason(ctx, err))
	}

	return "/settings/accounts/" + account.ID.String() + "?added=1"
}

func (h *AccountHandler) user(w http.ResponseWriter, r *http.Request) (users.User, string, bool) {
	cookie, err := r.Cookie(h.cookies.SessionName())

	return h.resolveUser(w, r, cookie, err)
}

func (h *AccountHandler) finishUser(w http.ResponseWriter, r *http.Request) (users.User, bool) {
	cookie, err := r.Cookie(h.cookies.SessionName())
	if err != nil {
		cookie, err = r.Cookie(accountSessionCookie)
	}

	user, _, ok := h.resolveUser(w, r, cookie, err)

	return user, ok
}

func (h *AccountHandler) resolveUser(w http.ResponseWriter, r *http.Request, cookie *http.Cookie, err error) (users.User, string, bool) {
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return users.User{}, "", false
	}

	user, err := h.sessions.ResolveSession(r.Context(), cookie.Value)
	if errors.Is(err, session.ErrUnauthenticated) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return users.User{}, "", false
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "resolve session", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return users.User{}, "", false
	}

	if !user.AcceptedTermsSince(domain.TermsUpdatedAt) {
		http.Redirect(w, r, "/", http.StatusSeeOther)

		return users.User{}, "", false
	}

	return user, cookie.Value, true
}

func (h *AccountHandler) oauthCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     accountOAuthCookie,
		Value:    value,
		Path:     accountOAuthCookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func (h *AccountHandler) sessionHandoffCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     accountSessionCookie,
		Value:    value,
		Path:     accountSessionPath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func pendingAccountFrom(r *http.Request) session.PendingLogin {
	cookie, err := r.Cookie(accountOAuthCookie)
	if err != nil {
		return session.PendingLogin{}
	}

	parts := strings.Split(cookie.Value, session.OAuthCookieDivider)
	if len(parts) != 3 {
		return session.PendingLogin{}
	}

	return session.PendingLogin{State: parts[0], Nonce: parts[1], Verifier: parts[2]}
}

func googleFailureReason(ctx context.Context, err error) string {
	reason := "failed"

	switch {
	case errors.Is(err, domain.ErrAccountLimit):
		reason = "limit"
	case errors.Is(err, service.ErrGoogleScopes):
		reason = "scopes"
	case errors.Is(err, service.ErrGoogleUnverified):
		reason = "unverified"
	case errors.Is(err, service.ErrAdminPolicy):
		reason = "admin_policy"
	case errors.Is(err, errs.ErrNotFound):
		reason = "not_found"
	}

	slog.WarnContext(ctx, "add google account failed", "reason", reason, "err", err)

	return reason
}

func redirectAddAccount(w http.ResponseWriter, r *http.Request, reason string) {
	http.Redirect(w, r, addAccountError(reason), http.StatusSeeOther)
}

func addAccountError(reason string) string {
	return addAccountPath + "?" + url.Values{"error": {reason}}.Encode()
}
