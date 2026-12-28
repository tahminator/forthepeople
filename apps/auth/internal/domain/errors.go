package domain

import (
	"fmt"

	"github.com/tahminator/forthepeople/internal/errs"
)

var (
	ErrNotAnAdmin       = fmt.Errorf("%w: only admins can manage access", errs.ErrNotAllowed)
	ErrGlobalAdminOnly  = fmt.Errorf("%w: only global admins can do this", errs.ErrNotAllowed)
	ErrRequestExpired   = fmt.Errorf("%w: this sign-in request expired; go back to the app and sign in again", errs.ErrNotFound)
	ErrNoManagedAccess  = fmt.Errorf("%w: give them access to at least one app you manage", errs.ErrInvalid)
	ErrSelfAdminRemoval = fmt.Errorf("%w: you cannot remove your own admin access", errs.ErrConflict)
	ErrSelfDeletion     = fmt.Errorf("%w: you cannot remove yourself", errs.ErrConflict)
	ErrUnknownApp       = fmt.Errorf("%w: this service account is not an app registered with auth", errs.ErrNotAllowed)
	ErrKeyMismatch      = fmt.Errorf("%w: auth already holds a different key for this app", errs.ErrConflict)
	ErrBadSecretKey     = fmt.Errorf("%w: a secret key is exactly 32 characters", errs.ErrInvalid)
)
