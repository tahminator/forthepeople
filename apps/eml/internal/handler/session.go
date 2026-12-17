package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type SessionResolver interface {
	ResolveSession(ctx context.Context, token string) (users.User, error)
}

func browserUser(w http.ResponseWriter, r *http.Request, sessions SessionResolver) (users.User, bool) {
	cookie, err := r.Cookie(session.CookieName(domain.App))
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return users.User{}, false
	}

	user, err := sessions.ResolveSession(r.Context(), cookie.Value)
	if errors.Is(err, session.ErrUnauthenticated) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return users.User{}, false
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "resolve session", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return users.User{}, false
	}

	if !user.AcceptedTermsSince(domain.TermsUpdatedAt) {
		http.Redirect(w, r, "/", http.StatusSeeOther)

		return users.User{}, false
	}

	return user, true
}
