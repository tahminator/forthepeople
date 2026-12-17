package httpkit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/errs"
)

func Problem(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, errs.ErrNotFound):
		return huma.Error404NotFound("resource not found")
	case errors.Is(err, errs.ErrNotAllowed):
		return huma.Error403Forbidden(errs.Detail(err, errs.ErrNotAllowed))
	case errors.Is(err, errs.ErrConflict):
		return huma.Error409Conflict(errs.Detail(err, errs.ErrConflict))
	case errors.Is(err, errs.ErrUnsupported):
		return huma.Error422UnprocessableEntity(errs.Detail(err, errs.ErrUnsupported))
	case errors.Is(err, errs.ErrInvalid):
		return huma.Error422UnprocessableEntity(errs.Detail(err, errs.ErrInvalid))
	case errors.Is(err, errs.ErrNotConfirmed):
		return huma.Error422UnprocessableEntity(errs.Detail(err, errs.ErrNotConfirmed))
	case errors.Is(err, errs.ErrThrottled):
		return Throttled(err, "Try again in a moment.")
	case errors.Is(err, errs.ErrUnavailable):
		slog.WarnContext(ctx, "upstream unavailable", "err", err)

		return huma.Error503ServiceUnavailable("an upstream service is unavailable, try again later")
	}

	slog.ErrorContext(ctx, "request failed", "err", err)

	return huma.Error500InternalServerError("internal error")
}

func Throttled(err error, reason string) error {
	var throttledErr *errs.ThrottledError

	if !errors.As(err, &throttledErr) {
		return huma.Error429TooManyRequests("too many requests, try again later")
	}

	seconds := max(int(math.Ceil(throttledErr.RetryAfter.Seconds())), 1)
	headers := http.Header{}
	headers.Set("Retry-After", strconv.Itoa(seconds))

	return huma.ErrorWithHeaders(
		huma.Error429TooManyRequests(fmt.Sprintf("%s Try again in %s.", reason, waitText(seconds))),
		headers,
	)
}

func waitText(seconds int) string {
	if seconds < 60 {
		return fmt.Sprintf("%d seconds", seconds)
	}

	minutes := (seconds + 59) / 60
	if minutes == 1 {
		return "1 minute"
	}

	return fmt.Sprintf("%d minutes", minutes)
}

func ParseID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, huma.Error404NotFound("resource not found")
	}

	return id, nil
}
