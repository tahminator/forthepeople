package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	mailboxOAuthCookie     = "eml_mailbox_oauth"
	mailboxOAuthCookiePath = "/mailboxes/google/"
	googleFinishPath       = "/mailboxes/google/finish"
	addMailboxPath         = "/settings/mailboxes/new"
)

type MailboxHandler struct {
	mailboxes *service.MailboxService
	sessions  SessionResolver
	cookies   session.CookieConfig
}

func NewMailboxHandler(mailboxes *service.MailboxService, sessions SessionResolver, cookies session.CookieConfig) *MailboxHandler {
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
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "discover-mailbox",
		Method:      http.MethodPost,
		Path:        "/mailboxes/discover",
		Summary:     "Suggest how to add an email address: Google, or IMAP and SMTP settings",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.discover)

	huma.Register(api, huma.Operation{
		OperationID:   "add-imap-mailbox",
		Method:        http.MethodPost,
		Path:          "/mailboxes/imap",
		Summary:       "Sign in to IMAP and SMTP, then add the mailbox; re-adding an address reconnects it",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.addIMAP)

	huma.Register(api, huma.Operation{
		OperationID: "update-mailbox",
		Method:      http.MethodPatch,
		Path:        "/mailboxes/{mailboxId}",
		Summary:     "Rename, recolor, reorder or make a mailbox the default",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID: "reorder-mailboxes",
		Method:      http.MethodPut,
		Path:        "/mailboxes/order",
		Summary:     "Save the display order of the user's mailboxes",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.reorder)

	huma.Register(api, huma.Operation{
		OperationID: "update-mailbox-password",
		Method:      http.MethodPut,
		Path:        "/mailboxes/{mailboxId}/password",
		Summary:     "Reconnect an IMAP mailbox with a new password",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.updatePassword)

	huma.Register(api, huma.Operation{
		OperationID:   "remove-mailbox",
		Method:        http.MethodDelete,
		Path:          "/mailboxes/{mailboxId}",
		Summary:       "Remove a mailbox from eml; mail stays on the server",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *MailboxHandler) list(ctx context.Context, _ *struct{}) (*MailboxListOutput, error) {
	mailboxes, err := h.mailboxes.List(ctx, users.Current(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	return mailboxListOutput(mailboxes), nil
}

func (h *MailboxHandler) reorder(ctx context.Context, input *ReorderMailboxesInput) (*MailboxListOutput, error) {
	mailboxes, err := h.mailboxes.Reorder(ctx, users.Current(ctx), input.Body.MailboxIDs)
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
	mailbox, err := h.mailboxes.AddIMAP(ctx, users.Current(ctx), domain.IMAPSettings{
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
	id, err := httpkit.ParseID(input.MailboxID)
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

	mailbox, err := h.mailboxes.Update(ctx, users.Current(ctx), id, patch)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MailboxOutput{Body: newMailbox(mailbox)}, nil
}

func (h *MailboxHandler) updatePassword(ctx context.Context, input *UpdateMailboxPasswordInput) (*MailboxOutput, error) {
	id, err := httpkit.ParseID(input.MailboxID)
	if err != nil {
		return nil, err
	}

	mailbox, err := h.mailboxes.UpdatePassword(ctx, users.Current(ctx), id, input.Body.Password)
	if err != nil {
		return nil, mailboxProblem(ctx, err)
	}

	return &MailboxOutput{Body: newMailbox(mailbox)}, nil
}

func (h *MailboxHandler) remove(ctx context.Context, input *MailboxPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.MailboxID)
	if err != nil {
		return nil, err
	}

	if err := h.mailboxes.Remove(ctx, users.Current(ctx), id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *MailboxHandler) GoogleStart(w http.ResponseWriter, r *http.Request) {
	user, ok := browserUser(w, r, h.sessions)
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

	pending := strings.Join([]string{start.Pending.State, start.Pending.Nonce, start.Pending.Verifier}, session.OAuthCookieDivider)

	http.SetCookie(w, h.oauthCookie(pending, session.OAuthCookieMaxAge))
	http.Redirect(w, r, start.URL, http.StatusFound)
}

func (h *MailboxHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	forwardCallback(w, r, googleFinishPath, "Adding mailbox", "Adding your mailbox.")
}

func (h *MailboxHandler) GoogleFinish(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.oauthCookie("", -1))

	user, ok := browserUser(w, r, h.sessions)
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

func pendingMailboxFrom(r *http.Request) session.PendingLogin {
	cookie, err := r.Cookie(mailboxOAuthCookie)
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
	case errors.Is(err, errs.ErrUnavailable):
		reason = "unavailable"
	case errors.Is(err, errs.ErrNotFound):
		reason = "not_found"
	}

	slog.WarnContext(ctx, "add google mailbox failed", "reason", reason, "err", err)

	return reason
}

func redirectAddMailbox(w http.ResponseWriter, r *http.Request, reason string) {
	http.Redirect(w, r, addMailboxPath+"?"+url.Values{"error": {reason}}.Encode(), http.StatusSeeOther)
}

func mailboxProblem(ctx context.Context, err error) error {
	if errors.Is(err, errs.ErrThrottled) {
		return httpkit.Throttled(err, "Too many sign-in attempts.")
	}

	return problem(ctx, err)
}
