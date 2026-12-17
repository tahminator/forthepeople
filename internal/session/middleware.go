package session

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/users"
)

type resolver interface {
	ResolveSession(ctx context.Context, raw string) (users.User, error)
}

func RequireSession(api huma.API, app string, sessions resolver) func(ctx huma.Context, next func(huma.Context)) {
	cookieName := CookieName(app)

	return func(ctx huma.Context, next func(huma.Context)) {
		cookie, err := huma.ReadCookie(ctx, cookieName)
		if err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "sign in required")

			return
		}

		user, err := sessions.ResolveSession(ctx.Context(), cookie.Value)
		if errors.Is(err, ErrUnauthenticated) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "sign in required")

			return
		}

		if err != nil {
			slog.ErrorContext(ctx.Context(), "resolve session", "err", err)
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "internal error")

			return
		}

		next(WithSession(ctx, user, cookie.Value))
	}
}

func RequireAdmin(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !users.Current(ctx.Context()).IsAdmin {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "admin access required")

			return
		}

		next(ctx)
	}
}

func TermsRequiredDetail(app string) string {
	return "accept the terms in the " + app + " app to continue"
}

func RequireTerms(api huma.API, app string, termsUpdatedAt time.Time) func(ctx huma.Context, next func(huma.Context)) {
	detail := TermsRequiredDetail(app)

	return func(ctx huma.Context, next func(huma.Context)) {
		if !users.Current(ctx.Context()).AcceptedTermsSince(termsUpdatedAt) {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, detail)

			return
		}

		next(ctx)
	}
}

func SecurityScheme(app string) *huma.SecurityScheme {
	return &huma.SecurityScheme{
		Type: "apiKey",
		In:   "cookie",
		Name: CookieName(app),
	}
}
