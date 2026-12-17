package errs

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrNotAllowed     = errors.New("not allowed")
	ErrConflict       = errors.New("conflict")
	ErrReauthRequired = errors.New("re-authentication required")
	ErrUnavailable    = errors.New("unavailable")
	ErrUnsupported    = errors.New("not supported")
	ErrNotConfirmed   = errors.New("not confirmed")
	ErrInvalid        = errors.New("invalid")
	ErrThrottled      = errors.New("throttled")
)

type ThrottledError struct {
	RetryAfter time.Duration
}

func (e *ThrottledError) Error() string {
	return fmt.Sprintf("%s: try again in %s", ErrThrottled, e.RetryAfter.Round(time.Second))
}

func (e *ThrottledError) Is(target error) bool {
	return target == ErrThrottled
}

func Detail(err, sentinel error) string {
	return strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
}
