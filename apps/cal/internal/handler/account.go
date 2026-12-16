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
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/cal/internal/domain"
	"github.com/tahminator/cal/internal/service"
)

const (
	accountOAuthCookie     = "cal_account_oauth"
	accountOAuthCookiePath = "/accounts/google/"
	accountSessionCookie   = "cal_account_session"
	accountSessionPath     = "/accounts/google/finish"
	googleFinishPath       = "/accounts/google/finish"
	addAccountPath         = "/settings/accounts/new"
)

type SessionResolver interface {
	ResolveSession(ctx context.Context, token string) (domain.User, error)
}

type AccountHandler struct {
	accounts *service.AccountService
	sessions SessionResolver
	cookies  CookieConfig
}

func NewAccountHandler(accounts *service.AccountService, sessions SessionResolver, cookies CookieConfig) *AccountHandler {
	return &AccountHandler{accounts: accounts, sessions: sessions, cookies: cookies}
}

func (h *AccountHandler) Register(api huma.API) {
	tags := []string{"accounts"}

	huma.Register(api, huma.Operation{
		OperationID: "list-accounts",
		Method:      http.MethodGet,
		Path:        "/accounts",
		Summary:     "The signed-in user's Google accounts in display order",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "update-account",
		Method:      http.MethodPatch,
		Path:        "/accounts/{accountId}",
		Summary:     "Rename, recolor, reorder, toggle notifications or make an account the default",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "remove-account",
		Method:        http.MethodDelete,
		Path:          "/accounts/{accountId}",
		Summary:       "Remove an account from cal; events stay in Google Calendar",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *AccountHandler) list(ctx context.Context, _ *struct{}) (*AccountListOutput, error) {
	accounts, err := h.accounts.List(ctx, UserFrom(ctx))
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
	id, err := parseID(input.AccountID)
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

	account, err := h.accounts.Update(ctx, UserFrom(ctx), id, patch)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &AccountOutput{Body: newAccount(account)}, nil
}

func (h *AccountHandler) remove(ctx context.Context, input *AccountPathInput) (*struct{}, error) {
	id, err := parseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	if err := h.accounts.Remove(ctx, UserFrom(ctx), id); err != nil {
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

	pending := strings.Join([]string{start.Pending.State, start.Pending.Nonce, start.Pending.Verifier}, oauthCookieDivider)

	http.SetCookie(w, h.oauthCookie(pending, oauthCookieMaxAge))
	http.SetCookie(w, h.sessionHandoffCookie(sessionToken, oauthCookieMaxAge))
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

	target := googleFinishPath + "?" + forward.Encode()
	next := html.EscapeString(target)
	scriptTarget := strconv.Quote(target)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(http.StatusOK)

	_, _ = io.WriteString(w, `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">`+
		`<meta http-equiv="refresh" content="0;url=`+next+`"><script>globalThis.location.replace(`+scriptTarget+`)</script>`+
		`<title>Adding account</title><p>Adding your Google account. <a href="`+next+`">Continue</a></p>`)
}

func (h *AccountHandler) GoogleFinish(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.oauthCookie("", -1))
	http.SetCookie(w, h.sessionHandoffCookie("", -1))

	user, ok := h.finishUser(w, r)
	if !ok {
		return
	}

	query := r.URL.Query()

	switch query.Get("error") {
	case "":
	case "access_denied":
		redirectAddAccount(w, r, "denied")

		return
	case "admin_policy_enforced":
		redirectAddAccount(w, r, "admin_policy")

		return
	default:
		redirectAddAccount(w, r, "failed")

		return
	}

	account, err := h.accounts.FinishGoogle(r.Context(), user, service.GoogleAccountCallback{
		Code:    query.Get("code"),
		State:   query.Get("state"),
		Pending: pendingAccountFrom(r),
	})
	if err != nil {
		redirectAddAccount(w, r, googleFailureReason(r.Context(), err))

		return
	}

	http.Redirect(w, r, "/settings/accounts/"+account.ID.String()+"?added=1", http.StatusSeeOther)
}

func (h *AccountHandler) user(w http.ResponseWriter, r *http.Request) (domain.User, string, bool) {
	cookie, err := r.Cookie(SessionCookie)

	return h.resolveUser(w, r, cookie, err)
}

func (h *AccountHandler) finishUser(w http.ResponseWriter, r *http.Request) (domain.User, bool) {
	cookie, err := r.Cookie(SessionCookie)
	if err != nil {
		cookie, err = r.Cookie(accountSessionCookie)
	}

	user, _, ok := h.resolveUser(w, r, cookie, err)

	return user, ok
}

func (h *AccountHandler) resolveUser(w http.ResponseWriter, r *http.Request, cookie *http.Cookie, err error) (domain.User, string, bool) {
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return domain.User{}, "", false
	}

	user, err := h.sessions.ResolveSession(r.Context(), cookie.Value)
	if errors.Is(err, service.ErrUnauthenticated) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return domain.User{}, "", false
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "resolve session", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return domain.User{}, "", false
	}

	if !user.AcceptedTerms() {
		http.Redirect(w, r, "/", http.StatusSeeOther)

		return domain.User{}, "", false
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

func pendingAccountFrom(r *http.Request) service.PendingLogin {
	cookie, err := r.Cookie(accountOAuthCookie)
	if err != nil {
		return service.PendingLogin{}
	}

	parts := strings.Split(cookie.Value, oauthCookieDivider)
	if len(parts) != 3 {
		return service.PendingLogin{}
	}

	return service.PendingLogin{State: parts[0], Nonce: parts[1], Verifier: parts[2]}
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
	case errors.Is(err, domain.ErrNotFound):
		reason = "not_found"
	}

	slog.WarnContext(ctx, "add google account failed", "reason", reason, "err", err)

	return reason
}

func redirectAddAccount(w http.ResponseWriter, r *http.Request, reason string) {
	http.Redirect(w, r, addAccountPath+"?"+url.Values{"error": {reason}}.Encode(), http.StatusSeeOther)
}
