package users

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
)

type currentKey struct{}

func WithCurrent(ctx huma.Context, user User) huma.Context {
	return huma.WithValue(ctx, currentKey{}, user)
}

func Current(ctx context.Context) User {
	user, _ := ctx.Value(currentKey{}).(User)

	return user
}
