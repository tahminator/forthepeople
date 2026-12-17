package users

import (
	"context"
	"fmt"
	"strings"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
)

const AccountDeletionPhrase = "I want to delete my account"

type AdminCounter interface {
	CountAdmins(ctx context.Context) (int, error)
}

func CheckUpdate(actor, current User, email string, isAdmin bool) error {
	if actor.ID == current.ID && !isAdmin {
		return fmt.Errorf("%w: you cannot remove your own admin access", errs.ErrConflict)
	}

	if current.GoogleSub != nil && !strings.EqualFold(current.Email, email) {
		return fmt.Errorf("%w: %s has already signed in, so their email cannot change; remove them and add the new email instead", errs.ErrConflict, current.Email)
	}

	return nil
}

func CheckDelete(actor User, id uuid.UUID) error {
	if actor.ID == id {
		return fmt.Errorf("%w: you cannot remove yourself", errs.ErrConflict)
	}

	return nil
}

func CheckAccountDeletion(ctx context.Context, admins AdminCounter, user User, confirmation string) error {
	if strings.TrimSpace(confirmation) != AccountDeletionPhrase {
		return fmt.Errorf("%w: type %q to delete your account", errs.ErrNotConfirmed, AccountDeletionPhrase)
	}

	if !user.IsAdmin {
		return nil
	}

	count, err := admins.CountAdmins(ctx)
	if err != nil {
		return fmt.Errorf("count admins: %w", err)
	}

	if count <= 1 {
		return fmt.Errorf("%w: you are the only admin, so make someone else an admin before deleting your account", errs.ErrConflict)
	}

	return nil
}
