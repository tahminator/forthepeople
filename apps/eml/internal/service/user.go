package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
)

const AccountDeletionPhrase = "I want to delete my account"

type GrantRevoker interface {
	RevokeAll(ctx context.Context, userID uuid.UUID) error
}

type UserService struct {
	users    repository.UserRepository
	revokers []GrantRevoker
}

func NewUserService(users repository.UserRepository, revokers ...GrantRevoker) *UserService {
	return &UserService{users: users, revokers: revokers}
}

func (s *UserService) Create(ctx context.Context, email string, isAdmin bool) (domain.User, error) {
	return s.users.Create(ctx, strings.TrimSpace(email), isAdmin)
}

func (s *UserService) Update(ctx context.Context, actor domain.User, id uuid.UUID, input domain.UserUpdate) (domain.User, error) {
	input.Email = strings.TrimSpace(input.Email)

	if actor.ID == id && !input.IsAdmin {
		return domain.User{}, fmt.Errorf("%w: you cannot remove your own admin access", domain.ErrConflict)
	}

	current, err := s.users.FindByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}

	if current.GoogleSub != nil && !strings.EqualFold(current.Email, input.Email) {
		return domain.User{}, fmt.Errorf("%w: %s has already signed in, so their email cannot change; remove them and add the new email instead", domain.ErrConflict, current.Email)
	}

	return s.users.Update(ctx, id, input)
}

func (s *UserService) Delete(ctx context.Context, actor domain.User, id uuid.UUID) error {
	if actor.ID == id {
		return fmt.Errorf("%w: you cannot remove yourself", domain.ErrConflict)
	}

	if _, err := s.users.FindByID(ctx, id); err != nil {
		return err
	}

	return s.delete(ctx, id)
}

func (s *UserService) DeleteAccount(ctx context.Context, user domain.User, confirmation string) error {
	if strings.TrimSpace(confirmation) != AccountDeletionPhrase {
		return fmt.Errorf("%w: type %q to delete your account", domain.ErrNotConfirmed, AccountDeletionPhrase)
	}

	if user.IsAdmin {
		admins, err := s.users.CountAdmins(ctx)
		if err != nil {
			return fmt.Errorf("count admins: %w", err)
		}

		if admins <= 1 {
			return fmt.Errorf("%w: you are the only admin, so make someone else an admin before deleting your account", domain.ErrConflict)
		}
	}

	return s.delete(ctx, user.ID)
}

func (s *UserService) delete(ctx context.Context, id uuid.UUID) error {
	for _, revoker := range s.revokers {
		if err := revoker.RevokeAll(ctx, id); err != nil {
			slog.WarnContext(ctx, "revoke grants before deleting user", "user", id, "err", err)
		}
	}

	return s.users.Delete(ctx, id)
}

func (s *UserService) AcceptTerms(ctx context.Context, actor domain.User) (domain.User, error) {
	return s.users.AcceptTerms(ctx, actor.ID)
}
