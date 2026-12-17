package handler

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	calOAuthCookie     = "eml_cal_oauth"
	calOAuthCookiePath = "/cal/connect/"
	calFinishPath      = "/cal/connect/finish"
	calSettingsPath    = "/settings/cal"
)

type CalHandler struct {
	cal      *service.CalService
	sessions SessionResolver
	cookies  session.CookieConfig
}

func NewCalHandler(cal *service.CalService, sessions SessionResolver, cookies session.CookieConfig) *CalHandler {
	return &CalHandler{cal: cal, sessions: sessions, cookies: cookies}
}

func (h *CalHandler) Register(api huma.API) {
	tags := []string{"cal"}

	huma.Register(api, huma.Operation{
		OperationID: "get-cal",
		Method:      http.MethodGet,
		Path:        "/cal",
		Summary:     "Whether cal is set up on this server and whether the user connected eml to it",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.status)

	huma.Register(api, huma.Operation{
		OperationID:   "disconnect-cal",
		Method:        http.MethodDelete,
		Path:          "/cal",
		Summary:       "Revoke eml's access to cal and forget the connection",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.disconnect)

	huma.Register(api, huma.Operation{
		OperationID: "create-cal-embed",
		Method:      http.MethodPost,
		Path:        "/cal/embeds",
		Summary:     "Get a short-lived cal URL that shows an invite's event live",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.embed)
}

func (h *CalHandler) status(ctx context.Context, _ *struct{}) (*CalStatusOutput, error) {
	status, err := h.cal.Status(ctx, users.Current(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CalStatusOutput{Body: newCalStatus(status)}, nil
}

func (h *CalHandler) disconnect(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := h.cal.Disconnect(ctx, users.Current(ctx)); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *CalHandler) embed(ctx context.Context, input *CreateCalEmbedInput) (*CalEmbedOutput, error) {
	embed, err := h.cal.Embed(ctx, users.Current(ctx), service.CalEmbedRequest{
		ICalUID:   input.Body.ICalUID,
		Start:     input.Body.Start,
		MailboxID: input.Body.MailboxID,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CalEmbedOutput{Body: CalEmbed{URL: embed.URL, ExpiresAt: embed.ExpiresAt}}, nil
}

func (h *CalHandler) ConnectStart(w http.ResponseWriter, r *http.Request) {
	if _, ok := browserUser(w, r, h.sessions); !ok {
		return
	}

	start, err := h.cal.StartConnect(r.Context())
	if err != nil {
		redirectCalSettings(w, r, calFailureReason(r.Context(), err))

		return
	}

	pending := strings.Join([]string{
		start.Pending.State,
		start.Pending.Verifier,
		base64.RawURLEncoding.EncodeToString([]byte(start.Pending.ClientID)),
	}, session.OAuthCookieDivider)

	http.SetCookie(w, h.oauthCookie(pending, session.OAuthCookieMaxAge))
	http.Redirect(w, r, start.URL, http.StatusFound)
}

func (h *CalHandler) ConnectCallback(w http.ResponseWriter, r *http.Request) {
	forwardCallback(w, r, calFinishPath, "Connecting cal", "Connecting eml to cal.")
}

func (h *CalHandler) ConnectFinish(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.oauthCookie("", -1))

	user, ok := browserUser(w, r, h.sessions)
	if !ok {
		return
	}

	query := r.URL.Query()

	switch query.Get("error") {
	case "":
	case "access_denied":
		redirectCalSettings(w, r, "denied")

		return
	default:
		redirectCalSettings(w, r, "failed")

		return
	}

	err := h.cal.FinishConnect(r.Context(), user, service.CalConnectCallback{
		Code:    query.Get("code"),
		State:   query.Get("state"),
		Pending: pendingCalFrom(r),
	})
	if err != nil {
		redirectCalSettings(w, r, calFailureReason(r.Context(), err))

		return
	}

	http.Redirect(w, r, calSettingsPath+"?connected=1", http.StatusSeeOther)
}

func (h *CalHandler) oauthCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     calOAuthCookie,
		Value:    value,
		Path:     calOAuthCookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func pendingCalFrom(r *http.Request) service.CalPending {
	cookie, err := r.Cookie(calOAuthCookie)
	if err != nil {
		return service.CalPending{}
	}

	parts := strings.Split(cookie.Value, session.OAuthCookieDivider)
	if len(parts) != 3 {
		return service.CalPending{}
	}

	clientID, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return service.CalPending{}
	}

	return service.CalPending{State: parts[0], Verifier: parts[1], ClientID: string(clientID)}
}

func calFailureReason(ctx context.Context, err error) string {
	reason := "failed"

	switch {
	case errors.Is(err, service.ErrCalScopes):
		reason = "scopes"
	case errors.Is(err, service.ErrCalNotAvailable):
		reason = "not_available"
	case errors.Is(err, errs.ErrUnavailable):
		reason = "unavailable"
	}

	slog.WarnContext(ctx, "connect cal failed", "reason", reason, "err", err)

	return reason
}

func redirectCalSettings(w http.ResponseWriter, r *http.Request, reason string) {
	http.Redirect(w, r, calSettingsPath+"?"+url.Values{"error": {reason}}.Encode(), http.StatusSeeOther)
}
