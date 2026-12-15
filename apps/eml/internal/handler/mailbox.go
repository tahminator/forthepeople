package handler

import (
	"context"
	"errors"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/service"
)

const (
	mailboxOAuthCookie     = "eml_mailbox_oauth"
	mailboxOAuthCookiePath = "/mailboxes/google/"
	googleFinishPath       = "/mailboxes/google/finish"
	addMailboxPath         = "/settings/mailboxes/new"
)

type SessionResolver interface {
	ResolveSession(ctx context.Context, token string) (domain.User, error)
}

type MailboxHandler struct {
	mailboxes *service.MailboxService
	sessions  SessionResolver
	cookies   CookieConfig
}

func NewMailboxHandler(mailboxes *service.MailboxService, sessions SessionResolver, cookies CookieConfig) *MailboxHandler {
	return &MailboxHandler{mailboxes: mailboxes, sessions: sessions, cookies: cookies}
}

func (h *MailboxHandler) Register(api huma.API) {
	tags := []string{"mailboxes"}

	huma.Register(api, huma.Operation{
		OperationID: "list-mailboxes",
		Method:      http.MethodGet,
		Path:        "/mailboxes",
		Summary:     "The signed-in user's mailboxes in display order",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "discover-mailbox",
		Method:      http.MethodPost,
		Path:        "/mailboxes/discover",
		Summary:     "Suggest how to add an email address: Google, or IMAP and SMTP settings",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.discover)

	huma.Register(api, huma.Operation{
		OperationID:   "add-imap-mailbox",
		Method:        http.MethodPost,
		Path:          "/mailboxes/imap",
		Summary:       "Sign in to IMAP and SMTP, then add the mailbox; re-adding an address reconnects it",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.addIMAP)

	huma.Register(api, huma.Operation{
		OperationID: "update-mailbox",
		Method:      http.MethodPatch,
		Path:        "/mailboxes/{mailboxId}",
		Summary:     "Rename, recolor, reorder or make a mailbox the default",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID: "reorder-mailboxes",
		Method:      http.MethodPut,
		Path:        "/mailboxes/order",
		Summary:     "Save the display order of the user's mailboxes",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.reorder)

	huma.Register(api, huma.Operation{
		OperationID: "update-mailbox-password",
		Method:      http.MethodPut,
		Path:        "/mailboxes/{mailboxId}/password",
		Summary:     "Reconnect an IMAP mailbox with a new password",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.updatePassword)

	huma.Register(api, huma.Operation{
		OperationID:   "remove-mailbox",
		Method:        http.MethodDelete,
		Path:          "/mailboxes/{mailboxId}",
		Summary:       "Remove a mailbox from eml; mail stays on the server",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *MailboxHandler) list(ctx context.Context, _ *struct{}) (*MailboxListOutput, error) {
	mailboxes, err := h.mailboxes.List(ctx, UserFrom(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	return mailboxListOutput(mailboxes), nil
}

func (h *MailboxHandler) reorder(ctx context.Context, input *ReorderMailboxesInput) (*MailboxListOutput, error) {
	mailboxes, err := h.mailboxes.Reorder(ctx, UserFrom(ctx), input.Body.MailboxIDs)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return mailboxListOutput(mailboxes), nil
}

func mailboxListOutput(mailboxes []domain.Mailbox) *MailboxListOutput {
	items := make([]Mailbox, 0, len(mailboxes))

	for _, mailbox := range mailboxes {
		items = append(items, newMailbox(mailbox))
	}

	return &MailboxListOutput{Body: MailboxList{Items: items, Limit: domain.MailboxLimit}}
}

func (h *MailboxHandler) discover(ctx context.Context, input *DiscoverMailboxInput) (*MailboxDiscoveryOutput, error) {
	result, err := h.mailboxes.Discover(ctx, input.Body.Email)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MailboxDiscoveryOutput{Body: newMailboxDiscovery(result)}, nil
}

func (h *MailboxHandler) addIMAP(ctx context.Context, input *AddIMAPMailboxInput) (*MailboxOutput, error) {
	mailbox, err := h.mailboxes.AddIMAP(ctx, UserFrom(ctx), domain.IMAPSettings{
		Email:    input.Body.Email,
		Username: input.Body.Username,
		Password: input.Body.Password,
		IMAP:     input.Body.IMAP.domain(),
		SMTP:     input.Body.SMTP.domain(),
	})
	if err != nil {
		return nil, mailboxProblem(ctx, err)
	}

	return &MailboxOutput{Body: newMailbox(mailbox)}, nil
}

func (h *MailboxHandler) update(ctx context.Context, input *UpdateMailboxInput) (*MailboxOutput, error) {
	id, err := parseID(input.MailboxID)
	if err != nil {
		return nil, err
	}

	patch := service.MailboxPatch{
		DisplayName: input.Body.DisplayName,
		SenderName:  input.Body.SenderName,
		Position:    input.Body.Position,
		Default:     input.Body.IsDefault != nil && *input.Body.IsDefault,
	}

	if input.Body.Color != nil {
		patch.Color = new(domain.MailboxColor(*input.Body.Color))
	}

	mailbox, err := h.mailboxes.Update(ctx, UserFrom(ctx), id, patch)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MailboxOutput{Body: newMailbox(mailbox)}, nil
}

func (h *MailboxHandler) updatePassword(ctx context.Context, input *UpdateMailboxPasswordInput) (*MailboxOutput, error) {
	id, err := parseID(input.MailboxID)
	if err != nil {
		return nil, err
	}

	mailbox, err := h.mailboxes.UpdatePassword(ctx, UserFrom(ctx), id, input.Body.Password)
	if err != nil {
		return nil, mailboxProblem(ctx, err)
	}

	return &MailboxOutput{Body: newMailbox(mailbox)}, nil
}

func (h *MailboxHandler) remove(ctx context.Context, input *MailboxPathInput) (*struct{}, error) {
	id, err := parseID(input.MailboxID)
	if err != nil {
		return nil, err
	}

	if err := h.mailboxes.Remove(ctx, UserFrom(ctx), id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *MailboxHandler) GoogleStart(w http.ResponseWriter, r *http.Request) {
	user, ok := h.user(w, r)
	if !ok {
		return
	}

	var reconnect *uuid.UUID

	if raw := r.URL.Query().Get("mailbox"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			redirectAddMailbox(w, r, "failed")

			return
		}

		reconnect = &id
	}

	start, err := h.mailboxes.StartGoogle(r.Context(), user, reconnect, r.URL.Query().Get("email"))
	if err != nil {
		redirectAddMailbox(w, r, googleFailureReason(r.Context(), err))

		return
	}

	pending := strings.Join([]string{start.Pending.State, start.Pending.Nonce, start.Pending.Verifier}, oauthCookieDivider)

	http.SetCookie(w, h.oauthCookie(pending, oauthCookieMaxAge))
	http.Redirect(w, r, start.URL, http.StatusFound)
}

func (h *MailboxHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	forward := url.Values{}

	for _, key := range []string{"code", "state", "error"} {
		if value := query.Get(key); value != "" {
			forward.Set(key, value)
		}
	}

	next := html.EscapeString(googleFinishPath + "?" + forward.Encode())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(http.StatusOK)

	_, _ = io.WriteString(w, `<!doctype html><meta charset="utf-8"><meta http-equiv="refresh" content="0;url=`+next+`">`+
		`<title>Adding mailbox</title><p>Adding your mailbox. <a href="`+next+`">Continue</a></p>`)
}

func (h *MailboxHandler) GoogleFinish(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.oauthCookie("", -1))

	user, ok := h.user(w, r)
	if !ok {
		return
	}

	query := r.URL.Query()

	switch query.Get("error") {
	case "":
	case "access_denied":
		redirectAddMailbox(w, r, "denied")

		return
	case "admin_policy_enforced":
		redirectAddMailbox(w, r, "admin_policy")

		return
	default:
		redirectAddMailbox(w, r, "failed")

		return
	}

	mailbox, err := h.mailboxes.FinishGoogle(r.Context(), user, service.GoogleMailboxCallback{
		Code:    query.Get("code"),
		State:   query.Get("state"),
		Pending: pendingMailboxFrom(r),
	})
	if err != nil {
		redirectAddMailbox(w, r, googleFailureReason(r.Context(), err))

		return
	}

	http.Redirect(w, r, "/settings/mailboxes/"+mailbox.ID.String()+"?added=1", http.StatusSeeOther)
}

func (h *MailboxHandler) user(w http.ResponseWriter, r *http.Request) (domain.User, bool) {
	cookie, err := r.Cookie(SessionCookie)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return domain.User{}, false
	}

	user, err := h.sessions.ResolveSession(r.Context(), cookie.Value)
	if errors.Is(err, service.ErrUnauthenticated) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return domain.User{}, false
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "resolve session", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return domain.User{}, false
	}

	if !user.AcceptedTerms() {
		http.Redirect(w, r, "/", http.StatusSeeOther)

		return domain.User{}, false
	}

	return user, true
}

func (h *MailboxHandler) oauthCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     mailboxOAuthCookie,
		Value:    value,
		Path:     mailboxOAuthCookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func pendingMailboxFrom(r *http.Request) service.PendingLogin {
	cookie, err := r.Cookie(mailboxOAuthCookie)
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
	case errors.Is(err, domain.ErrMailboxLimit):
		reason = "limit"
	case errors.Is(err, service.ErrGoogleScopes):
		reason = "scopes"
	case errors.Is(err, service.ErrGoogleUnverified):
		reason = "unverified"
	case errors.Is(err, service.ErrKindMismatch):
		reason = "exists"
	case errors.Is(err, service.ErrAdminPolicy):
		reason = "admin_policy"
	case errors.Is(err, domain.ErrUnavailable):
		reason = "unavailable"
	case errors.Is(err, domain.ErrNotFound):
		reason = "not_found"
	}

	slog.WarnContext(ctx, "add google mailbox failed", "reason", reason, "err", err)

	return reason
}

func redirectAddMailbox(w http.ResponseWriter, r *http.Request, reason string) {
	http.Redirect(w, r, addMailboxPath+"?"+url.Values{"error": {reason}}.Encode(), http.StatusSeeOther)
}

func mailboxProblem(ctx context.Context, err error) error {
	if errors.Is(err, domain.ErrThrottled) {
		return throttled(err, "Too many sign-in attempts.")
	}

	return problem(ctx, err)
}
