package domain

import (
	"errors"
	"fmt"

	"github.com/tahminator/forthepeople/internal/errs"
)

var (
	ErrInvalidEmail = errors.New("not an email address")
	ErrMailboxLimit = fmt.Errorf("%w: you can connect up to %d mailboxes; remove one to add another", errs.ErrConflict, MailboxLimit)
)
