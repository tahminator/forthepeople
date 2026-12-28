package users

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
)

type GrantRevoker interface {
	RevokeAll(ctx context.Context, userID uuid.UUID) error
}

type AccessLeaver interface {
	Leave(ctx context.Context) error
}

type Service struct {
	users    Accounts
	access   AccessLeaver
	revokers []GrantRevoker
}

func NewService(users Accounts, access AccessLeaver, revokers ...GrantRevoker) *Service {
	return &Service{users: users, access: access, revokers: revokers}
}

func (s *Service) DeleteAccount(ctx context.Context, user User, confirmation string) error {
	if err := CheckAccountDeletion(ctx, s.users, user, confirmation); err != nil {
		return err
	}

	if err := s.access.Leave(ctx); err != nil {
		return err
	}

	err := s.delete(ctx, user.ID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	return err
}

func (s *Service) RemoveByEmail(ctx context.Context, email string) error {
	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	err = s.delete(ctx, user.ID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	return err
}

func (s *Service) SetAdmin(ctx context.Context, email string, isAdmin bool) error {
	return SetAdminByEmail(ctx, s.users, email, isAdmin)
}

func SetAdminByEmail(ctx context.Context, users Store, email string, isAdmin bool) error {
	user, err := users.FindByEmail(ctx, email)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	return users.SetAdmin(ctx, user.ID, isAdmin)
}

func (s *Service) delete(ctx context.Context, id uuid.UUID) error {
	for _, revoker := range s.revokers {
		if err := revoker.RevokeAll(ctx, id); err != nil {
			slog.WarnContext(ctx, "revoke grants before deleting user", "user", id, "err", err)
		}
	}

	return s.users.Delete(ctx, id)
}

func (s *Service) AcceptTerms(ctx context.Context, actor User) (User, error) {
	return s.users.AcceptTerms(ctx, actor.ID)
}
