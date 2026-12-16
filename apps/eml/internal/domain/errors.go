package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrNotAllowed     = errors.New("not allowed")
	ErrConflict       = errors.New("conflict")
	ErrReauthRequired = errors.New("re-authentication required")
	ErrUnavailable    = errors.New("unavailable")
	ErrInvalidToken   = errors.New("invalid access token")
	ErrUnsupported    = errors.New("not supported")
	ErrPushGone       = errors.New("push subscription gone")
	ErrNotConfirmed   = errors.New("not confirmed")
)

var (
	ErrInvalid      = errors.New("invalid")
	ErrInvalidEmail = errors.New("not an email address")
	ErrMailboxLimit = fmt.Errorf("%w: you can connect up to %d mailboxes; remove one to add another", ErrConflict, MailboxLimit)
)
