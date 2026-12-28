package handler

import (
	"context"

	"github.com/tahminator/forthepeople/internal/httpkit"
)

func problem(ctx context.Context, err error) error {
	return httpkit.Problem(ctx, err)
}
