package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/internal/users"
)

type connectionRevoker interface {
	RevokeAll(ctx context.Context, userID uuid.UUID) ([]string, error)
}

type UserService struct {
	users       repository.UserRepository
	connections connectionRevoker
}

func NewUserService(users repository.UserRepository, connections connectionRevoker) *UserService {
	return &UserService{users: users, connections: connections}
}

func (s *UserService) Create(ctx context.Context, email string, isAdmin bool) (domain.UserOverview, error) {
	return s.users.Create(ctx, strings.TrimSpace(email), isAdmin)
}

func (s *UserService) Update(ctx context.Context, actor users.User, id uuid.UUID, input domain.UserUpdate) (domain.UserOverview, error) {
	input.Email = strings.TrimSpace(input.Email)

	current, err := s.users.FindByID(ctx, id)
	if err != nil {
		return domain.UserOverview{}, err
	}

	if err := users.CheckUpdate(actor, current, input.Email, input.IsAdmin); err != nil {
		return domain.UserOverview{}, err
	}

	return s.users.Update(ctx, id, input)
}

func (s *UserService) Delete(ctx context.Context, actor users.User, id uuid.UUID) error {
	if err := users.CheckDelete(actor, id); err != nil {
		return err
	}

	if _, err := s.users.FindByID(ctx, id); err != nil {
		return err
	}

	unrevoked, err := s.purge(ctx, id)
	if err != nil {
		return err
	}

	if len(unrevoked) > 0 {
		slog.WarnContext(ctx, "removed user with banks still linked at Plaid", "user_id", id, "institutions", unrevoked)
	}

	return nil
}

func (s *UserService) DeleteAccount(ctx context.Context, user users.User, confirmation string) ([]string, error) {
	if err := users.CheckAccountDeletion(ctx, s.users, user, confirmation); err != nil {
		return nil, err
	}

	return s.purge(ctx, user.ID)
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
