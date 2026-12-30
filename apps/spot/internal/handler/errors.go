package handler

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

func problem(ctx context.Context, err error) error {
	if errors.Is(err, domain.ErrNotConnected) {
		return huma.Error404NotFound(errs.Detail(err, errs.ErrNotFound))
	}

	return httpkit.Problem(ctx, err)
}
