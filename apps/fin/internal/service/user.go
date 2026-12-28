package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"uuid"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

type connectionRevoker interface {
	RevokeAll(ctx context.Context, userID uuid.UUID) ([]string, error)
}

type UserService struct {
	users       repository.UserRepository
	access      users.AccessLeaver
	connections connectionRevoker
}

func NewUserService(users repository.UserRepository, access users.AccessLeaver, connections connectionRevoker) *UserService {
	return &UserService{users: users, access: access, connections: connections}
}

func (s *UserService) Update(ctx context.Context, id uuid.UUID, input domain.UserUpdate) (domain.UserOverview, error) {
	return s.users.Update(ctx, id, input)
}

func (s *UserService) DeleteAccount(ctx context.Context, user users.User, confirmation string) ([]string, error) {
	if err := users.CheckAccountDeletion(ctx, s.users, user, confirmation); err != nil {
		return nil, err
	}

	if err := s.access.Leave(ctx); err != nil {
		return nil, err
	}

	unrevoked, err := s.purge(ctx, user.ID)
	if errors.Is(err, errs.ErrNotFound) {
		return []string{}, nil
	}

	return unrevoked, err
}

func (s *UserService) RemoveByEmail(ctx context.Context, email string) error {
	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	unrevoked, err := s.purge(ctx, user.ID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	if len(unrevoked) > 0 {
		slog.WarnContext(ctx, "removed user with banks still linked at Plaid", "user_id", user.ID, "institutions", unrevoked)
	}

	return nil
}

func (s *UserService) SetAdmin(ctx context.Context, email string, isAdmin bool) error {
	return users.SetAdminByEmail(ctx, s.users, email, isAdmin)
}

func (s *UserService) purge(ctx context.Context, id uuid.UUID) ([]string, error) {
	unrevoked, err := s.connections.RevokeAll(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("revoke connections: %w", err)
	}

	if err := s.users.Delete(ctx, id); err != nil {
		return nil, err
	}

	return unrevoked, nil
}

func (s *UserService) AcceptTerms(ctx context.Context, actor users.User) (users.User, error) {
	return s.users.AcceptTerms(ctx, actor.ID)
}
