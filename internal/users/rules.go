package users

import (
	"context"
	"fmt"
	"strings"

	"github.com/tahminator/forthepeople/internal/errs"
)

const AccountDeletionPhrase = "I want to delete my account"

type AdminCounter interface {
	CountAdmins(ctx context.Context) (int, error)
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
