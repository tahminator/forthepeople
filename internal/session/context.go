package session

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/users"
)

type tokenKey struct{}

func WithSession(ctx huma.Context, user users.User, raw string) huma.Context {
	return huma.WithValue(users.WithCurrent(ctx, user), tokenKey{}, raw)
}

func tokenFrom(ctx context.Context) string {
	raw, _ := ctx.Value(tokenKey{}).(string)

	return raw
}
