package handler

import (
	"context"
	"html"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/session"
)

const ssoBodyLimit = 16 << 10

var (
	authorizeLimit   = ratelimit.Limit{Scope: "sso_authorize", Max: 60, Window: time.Minute}
	backChannelLimit = ratelimit.Limit{Scope: "sso_back_channel", Max: 60, Window: time.Minute}
)

type RateLimiter interface {
	Allow(ctx context.Context, limit ratelimit.Limit, key string) (ratelimit.Decision, error)
}

type SSOHandler struct {
	sso     *service.SSOService
	limiter RateLimiter
}

func NewSSOHandler(sso *service.SSOService, limiter RateLimiter) *SSOHandler {
	return &SSOHandler{sso: sso, limiter: limiter}
}

type tokenResponse struct {
	Sub           string  `json:"sub"`
	GoogleSub     string  `json:"google_sub"`
	Email         string  `json:"email"`
	EmailVerified bool    `json:"email_verified"`
	Name          *string `json:"name"`
	IsAdmin       bool    `json:"is_admin"`
	SessionID     string  `json:"sid"`
	Nonce         string  `json:"nonce"`
}

func (h *SSOHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	if !h.allow(w, r, authorizeLimit) {
		return
	}

	query := r.URL.Query()
	request := service.AuthorizeRequest{
		ClientID:            query.Get("client_id"),
		RedirectURI:         query.Get("redirect_uri"),
		State:               query.Get("state"),
		Nonce:               query.Get("nonce"),
		CodeChallenge:       query.Get("code_challenge"),
		CodeChallengeMethod: query.Get("code_challenge_method"),
	}

	var signIn *domain.SignIn
	if cookie, err := r.Cookie(session.CookieName(domain.App)); err == nil {
		if found, ok := h.sso.SignedIn(r.Context(), cookie.Value); ok {
			signIn = &found
		}
	}

	result, err := h.sso.Authorize(r.Context(), request, signIn)
	if err != nil {
		oauthErr, ok := oauth.AsError(err)
		if !ok {
			slog.ErrorContext(r.Context(), "sso authorize failed", "err", err)
			oauthErr = oauth.NewError(oauth.ErrServerError, "auth failed, try again")
		}

		writeErrorPage(w, oauthErr)

		return
	}

	if result.RequestToken != "" {
		http.Redirect(w, r, "/consent?"+url.Values{"request": {result.RequestToken}}.Encode(), http.StatusSeeOther)

		return
	}

	http.Redirect(w, r, result.RedirectTo, http.StatusFound)
}

func (h *SSOHandler) Token(w http.ResponseWriter, r *http.Request) {
	form, ok := h.backChannel(w, r)
	if !ok {
		return
	}

	claims, err := h.sso.Exchange(r.Context(), service.TokenRequest{
		ClientID:     form.Get("client_id"),
		GrantType:    form.Get("grant_type"),
		Code:         form.Get("code"),
		RedirectURI:  form.Get("redirect_uri"),
		CodeVerifier: form.Get("code_verifier"),
		SessionProof: form.Get("session_proof"),
	})
	if err != nil {
		writeOAuthError(r.Context(), w, err)

		return
	}

	oauth.WriteJSON(w, http.StatusOK, tokenResponse{
		Sub:           claims.UserID.String(),
		GoogleSub:     claims.GoogleSub,
		Email:         claims.Email,
		EmailVerified: true,
		Name:          claims.Name,
		IsAdmin:       claims.IsAdmin,
		SessionID:     claims.SessionID.String(),
		Nonce:         claims.Nonce,
	})
}

func (h *SSOHandler) Logout(w http.ResponseWriter, r *http.Request) {
	form, ok := h.backChannel(w, r)
	if !ok {
		return
	}

	if err := h.sso.EndSession(r.Context(), form.Get("client_id"), form.Get("session_proof")); err != nil {
		writeOAuthError(r.Context(), w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SSOHandler) Leave(w http.ResponseWriter, r *http.Request) {
	form, ok := h.backChannel(w, r)
	if !ok {
		return
	}

	if err := h.sso.Leave(r.Context(), form.Get("client_id"), form.Get("session_proof")); err != nil {
		writeOAuthError(r.Context(), w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SSOHandler) backChannel(w http.ResponseWriter, r *http.Request) (url.Values, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, ssoBodyLimit)

	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		oauth.WriteError(w, oauth.NewError(oauth.ErrInvalidRequest, "the body must be application/x-www-form-urlencoded"))

		return nil, false
	}

	if err := r.ParseForm(); err != nil {
		oauth.WriteError(w, oauth.NewError(oauth.ErrInvalidRequest, "the form body could not be parsed"))

		return nil, false
	}

	client := ""
	if found, ok := h.sso.Client(r.PostForm.Get("client_id")); ok {
		client = found.ID
	}

	if !h.allowKey(w, r, backChannelLimit, client+" "+httpkit.ClientIP(r)) {
		return nil, false
	}

	return r.PostForm, true
}

func (h *SSOHandler) allow(w http.ResponseWriter, r *http.Request, limit ratelimit.Limit) bool {
	return h.allowKey(w, r, limit, httpkit.ClientIP(r))
}

func (h *SSOHandler) allowKey(w http.ResponseWriter, r *http.Request, limit ratelimit.Limit, key string) bool {
	decision, err := h.limiter.Allow(r.Context(), limit, key)
	if err != nil {
		slog.ErrorContext(r.Context(), "sso rate limit", "err", err)
		oauth.WriteError(w, oauth.NewError(oauth.ErrServerError, "auth failed, try again"))

		return false
	}

	if !decision.Allowed {
		w.Header().Set("Retry-After", strconv.Itoa(max(int(math.Ceil(decision.RetryAfter.Seconds())), 1)))
		oauth.WriteError(w, oauth.NewError(oauth.ErrSlowDown, "too many requests, try again later"))

		return false
	}

	return true
}

func writeOAuthError(ctx context.Context, w http.ResponseWriter, err error) {
	if oauthErr, ok := oauth.AsError(err); ok {
		oauth.WriteError(w, oauthErr)

		return
	}

	slog.ErrorContext(ctx, "sso request failed", "err", err)
	oauth.WriteError(w, oauth.NewError(oauth.ErrServerError, "auth failed, try again"))
}

func writeErrorPage(w http.ResponseWriter, err *oauth.Error) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	w.Header().Set("X-Frame-Options", "DENY")
	w.WriteHeader(err.Status())

	_, _ = w.Write([]byte(`<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Can’t sign in</title>` +
		`<main style="font-family:system-ui,sans-serif;max-width:28rem;margin:4rem auto;padding:0 1.5rem;line-height:1.5">` +
		`<h1 style="font-size:1.5rem">Can’t sign in</h1><p>This sign-in link isn’t valid: ` + html.EscapeString(err.Description) +
		`.</p><p>Go back to the app and sign in again.</p></main>`))
}
