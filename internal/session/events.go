package session

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/identity"
)

const (
	eventBodyLimit   = 16 << 10
	appliedRetention = 2 * identity.EventMaxAge
)

type EventOpener interface {
	OpenEvent(ctx context.Context, keyID, signature string, body []byte) (identity.Event, error)
}

type AccountEvents interface {
	RemoveByEmail(ctx context.Context, email string) error
	SetAdmin(ctx context.Context, email string, isAdmin bool) error
}

type AppliedEvents interface {
	Apply(ctx context.Context, id uuid.UUID, apply func(ctx context.Context) error) (bool, error)
	Prune(ctx context.Context, before time.Time) error
}

type SSOHandler struct {
	opener   EventOpener
	sessions Store
	applied  AppliedEvents
	accounts AccountEvents
	ssoURL   string
	now      func() time.Time
}

func NewSSOHandler(opener EventOpener, sessions Store, applied AppliedEvents, accounts AccountEvents, ssoURL string) *SSOHandler {
	return &SSOHandler{opener: opener, sessions: sessions, applied: applied, accounts: accounts, ssoURL: ssoURL, now: time.Now}
}

func (h *SSOHandler) Events(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, eventBodyLimit))
	if err != nil {
		http.Error(w, "the event is too large", http.StatusRequestEntityTooLarge)

		return
	}

	received, err := h.opener.OpenEvent(r.Context(), r.Header.Get(identity.EventKeyIDHeader), r.Header.Get(identity.EventSigHeader), body)
	if errors.Is(err, identity.ErrBadEvent) {
		slog.WarnContext(r.Context(), "refused a sign-in event", "err", err)
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)

		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "open sign-in event", "err", err)
		http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)

		return
	}

	apply, ok := h.handler(received)
	if !ok {
		http.Error(w, "unknown or incomplete event", http.StatusBadRequest)

		return
	}

	applied, err := h.applied.Apply(r.Context(), received.ID, apply)
	if err != nil {
		slog.ErrorContext(r.Context(), "apply sign-in event", "kind", received.Kind, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

		return
	}

	if applied {
		if err := h.applied.Prune(r.Context(), h.now().Add(-appliedRetention)); err != nil {
			slog.WarnContext(r.Context(), "prune applied sign-in events", "err", err)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SSOHandler) handler(received identity.Event) (func(ctx context.Context) error, bool) {
	switch {
	case received.Kind == "logout" && received.SessionID != nil:
		return func(ctx context.Context) error {
			return h.sessions.DeleteByAuthSession(ctx, *received.SessionID)
		}, true
	case received.Kind == "access_updated" && received.Email != nil && received.IsAdmin != nil:
		return func(ctx context.Context) error {
			return h.accounts.SetAdmin(ctx, *received.Email, *received.IsAdmin)
		}, true
	case received.Kind == "access_removed" && received.Email != nil:
		return func(ctx context.Context) error {
			return h.accounts.RemoveByEmail(ctx, *received.Email)
		}, true
	}

	return nil, false
}

func (h *SSOHandler) Access(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, h.ssoURL+"/admin", http.StatusFound)
}

func (h *SSOHandler) Apps(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, h.ssoURL+"/apps", http.StatusFound)
}
