package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
)

const SessionCookie = "eml_session"

var cookieAuth = []map[string][]string{{"cookieAuth": {}}}

type sessionKey struct{}

type session struct {
	user  domain.User
	token string
}

func WithSession(ctx huma.Context, user domain.User, token string) huma.Context {
	return huma.WithValue(ctx, sessionKey{}, session{user: user, token: token})
}

func UserFrom(ctx context.Context) domain.User {
	current, _ := ctx.Value(sessionKey{}).(session)

	return current.user
}

func browserUser(w http.ResponseWriter, r *http.Request, sessions SessionResolver) (domain.User, bool) {
	cookie, err := r.Cookie(SessionCookie)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return domain.User{}, false
	}

	user, err := sessions.ResolveSession(r.Context(), cookie.Value)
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

func sessionTokenFrom(ctx context.Context) string {
	current, _ := ctx.Value(sessionKey{}).(session)

	return current.token
}
