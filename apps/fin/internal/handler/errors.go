package handler

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

var invalid = []error{
	domain.ErrInvalidKeys,
	domain.ErrInvalidBudget,
	domain.ErrInvalidCustomCategory,
	domain.ErrInvalidTransactionNote,
	domain.ErrInvalidImport,
}

func problem(ctx context.Context, err error) error {
	for _, sentinel := range invalid {
		if errors.Is(err, sentinel) {
			return huma.Error422UnprocessableEntity(errs.Detail(err, sentinel))
		}
	}

	if errors.Is(err, errs.ErrThrottled) {
		return httpkit.Throttled(err, "This bank was synced recently.")
	}

	return httpkit.Problem(ctx, err)
}
