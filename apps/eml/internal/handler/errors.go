package handler

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

func problem(ctx context.Context, err error) error {
	if errors.Is(err, errs.ErrReauthRequired) {
		return huma.Error409Conflict("this mailbox needs to be reconnected")
	}

	return httpkit.Problem(ctx, err)
}
