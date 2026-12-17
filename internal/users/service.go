package users

import (
	"context"
	"log/slog"
	"strings"
	"uuid"
)

type GrantRevoker interface {
	RevokeAll(ctx context.Context, userID uuid.UUID) error
}

type Service struct {
	users    AllowList
	revokers []GrantRevoker
}

func NewService(users AllowList, revokers ...GrantRevoker) *Service {
	return &Service{users: users, revokers: revokers}
}

func (s *Service) Create(ctx context.Context, email string, isAdmin bool) (User, error) {
	return s.users.Create(ctx, strings.TrimSpace(email), isAdmin)
}

func (s *Service) Update(ctx context.Context, actor User, id uuid.UUID, input Update) (User, error) {
	input.Email = strings.TrimSpace(input.Email)

	current, err := s.users.FindByID(ctx, id)
	if err != nil {
		return User{}, err
	}

	if err := CheckUpdate(actor, current, input.Email, input.IsAdmin); err != nil {
		return User{}, err
	}

	return s.users.Update(ctx, id, input)
}

func (s *Service) Delete(ctx context.Context, actor User, id uuid.UUID) error {
	if err := CheckDelete(actor, id); err != nil {
		return err
	}

	if _, err := s.users.FindByID(ctx, id); err != nil {
		return err
	}

	return s.delete(ctx, id)
}

func (s *Service) DeleteAccount(ctx context.Context, user User, confirmation string) error {
	if err := CheckAccountDeletion(ctx, s.users, user, confirmation); err != nil {
		return err
	}

	return s.delete(ctx, user.ID)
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
