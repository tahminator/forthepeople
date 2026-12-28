package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

type EventPublisher interface {
	Publish(ctx context.Context, events ...domain.Event) error
	Deliver(ctx context.Context, events ...domain.Event)
}

type GrantRevoker interface {
	RevokeResources(ctx context.Context, userID uuid.UUID, resources []string) error
}

type AccessService struct {
	members repository.MemberRepository
	events  EventPublisher
	grants  GrantRevoker
	clients domain.Clients
}

func NewAccessService(members repository.MemberRepository, events EventPublisher, grants GrantRevoker, clients domain.Clients) *AccessService {
	return &AccessService{members: members, events: events, grants: grants, clients: clients}
}

func (s *AccessService) Clients() domain.Clients {
	return s.clients
}

func (s *AccessService) Member(ctx context.Context, user users.User) (domain.Member, error) {
	return s.members.Find(ctx, user.ID)
}

func (s *AccessService) ManagedApps(member domain.Member) []string {
	return managedApps(member, s.clients)
}

func (s *AccessService) List(ctx context.Context, actor users.User, limit, offset int) ([]domain.Member, int, error) {
	member, err := s.manager(ctx, actor)
	if err != nil {
		return nil, 0, err
	}

	var apps []string
	if !member.IsAdmin {
		apps = managedApps(member, s.clients)
	}

	return s.members.List(ctx, apps, limit, offset)
}

func (s *AccessService) Create(ctx context.Context, actor users.User, input domain.MemberInput) (domain.Member, error) {
	manager, err := s.manager(ctx, actor)
	if err != nil {
		return domain.Member{}, err
	}

	input.Email = strings.TrimSpace(input.Email)

	existing, err := s.members.FindByEmail(ctx, input.Email)
	if err == nil {
		if manager.IsAdmin {
			return domain.Member{}, fmt.Errorf("%w: %s already exists; edit them instead", errs.ErrConflict, existing.Email)
		}

		plan, err := planAddition(manager, existing, input, s.clients)
		if err != nil {
			return domain.Member{}, err
		}

		return s.apply(ctx, existing, plan)
	}

	if !errors.Is(err, errs.ErrNotFound) {
		return domain.Member{}, err
	}

	plan, err := planAddition(manager, domain.Member{}, input, s.clients)
	if err != nil {
		return domain.Member{}, err
	}

	isAdmin := manager.IsAdmin && input.IsAdmin

	created, err := s.members.Create(ctx, input.Email, isAdmin)
	if err != nil {
		return domain.Member{}, err
	}

	plan.email = created.Email
	plan.isAdmin = isAdmin

	return s.apply(ctx, domain.Member{User: created}, plan)
}

func (s *AccessService) Update(ctx context.Context, actor users.User, id uuid.UUID, input domain.MemberInput) (domain.Member, error) {
	manager, err := s.manager(ctx, actor)
	if err != nil {
		return domain.Member{}, err
	}

	current, err := s.visible(ctx, manager, id)
	if err != nil {
		return domain.Member{}, err
	}

	plan, err := planChange(manager, current, input, s.clients)
	if err != nil {
		return domain.Member{}, err
	}

	return s.apply(ctx, current, plan)
}

func (s *AccessService) Delete(ctx context.Context, actor users.User, id uuid.UUID) error {
	manager, err := s.manager(ctx, actor)
	if err != nil {
		return err
	}

	if !manager.IsAdmin {
		return domain.ErrGlobalAdminOnly
	}

	if actor.ID == id {
		return domain.ErrSelfDeletion
	}

	member, err := s.members.Find(ctx, id)
	if err != nil {
		return err
	}

	return s.remove(ctx, member)
}

func (s *AccessService) DeleteAccount(ctx context.Context, user users.User, confirmation string) error {
	if err := users.CheckAccountDeletion(ctx, s.members, user, confirmation); err != nil {
		return err
	}

	member, err := s.members.Find(ctx, user.ID)
	if err != nil {
		return err
	}

	return s.remove(ctx, member)
}

func (s *AccessService) Leave(ctx context.Context, app string, userID uuid.UUID) error {
	member, err := s.members.Find(ctx, userID)
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	if _, ok := member.AccessTo(app); !ok {
		return nil
	}

	if err := s.members.RemoveAccess(ctx, member.ID, app); err != nil {
		return err
	}

	return s.revokeGrants(ctx, member.ID, app)
}

func (s *AccessService) revokeGrants(ctx context.Context, userID uuid.UUID, app string) error {
	client, ok := s.clients.Find(app)
	if !ok {
		return nil
	}

	return s.grants.RevokeResources(ctx, userID, client.ResourceURLs())
}

func (s *AccessService) manager(ctx context.Context, actor users.User) (domain.Member, error) {
	member, err := s.members.Find(ctx, actor.ID)
	if err != nil {
		return domain.Member{}, err
	}

	if len(managedApps(member, s.clients)) == 0 && !member.IsAdmin {
		return domain.Member{}, domain.ErrNotAnAdmin
	}

	return member, nil
}

func (s *AccessService) visible(ctx context.Context, manager domain.Member, id uuid.UUID) (domain.Member, error) {
	member, err := s.members.Find(ctx, id)
	if err != nil {
		return domain.Member{}, err
	}

	if manager.IsAdmin {
		return member, nil
	}

	shared := slices.ContainsFunc(managedApps(manager, s.clients), func(app string) bool {
		_, ok := member.AccessTo(app)

		return ok
	})
	if !shared {
		return domain.Member{}, errs.ErrNotFound
	}

	return member, nil
}

func (s *AccessService) apply(ctx context.Context, current domain.Member, plan accessPlan) (domain.Member, error) {
	after := domain.Member{User: current.User, Access: plan.access}
	after.Email, after.IsAdmin = plan.email, plan.isAdmin

	change := domain.AccessChange{UserID: current.ID, Events: changeEvents(current, after, s.clients)}
	if current.Email != plan.email || current.IsAdmin != plan.isAdmin {
		change.Account = &domain.AccountChange{Email: plan.email, IsAdmin: plan.isAdmin}
	}

	for _, access := range current.Access {
		if _, keep := after.AccessTo(access.App); !keep {
			change.Removed = append(change.Removed, access.App)
		}
	}

	for _, access := range plan.access {
		if before, had := current.AccessTo(access.App); !had || before != access {
			change.Granted = append(change.Granted, access)
		}
	}

	events, err := s.members.Apply(ctx, change)
	if err != nil {
		return domain.Member{}, err
	}

	s.events.Deliver(ctx, events...)

	for _, app := range change.Removed {
		if err := s.revokeGrants(ctx, current.ID, app); err != nil {
			return domain.Member{}, err
		}
	}

	return s.members.Find(ctx, current.ID)
}

func (s *AccessService) remove(ctx context.Context, member domain.Member) error {
	events, err := s.members.Remove(ctx, member.ID, removalEvents(member))
	if err != nil {
		return err
	}

	s.events.Deliver(ctx, events...)

	return nil
}
