package service

import (
	"fmt"
	"slices"
	"strings"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
)

type accessPlan struct {
	email   string
	isAdmin bool
	access  []domain.Access
}

func managedApps(actor domain.Member, clients domain.Clients) []string {
	var apps []string
	for _, id := range clients.IDs() {
		if actor.Manages(id) {
			apps = append(apps, id)
		}
	}

	return apps
}

func planChange(actor, current domain.Member, input domain.MemberInput, clients domain.Clients) (accessPlan, error) {
	requested, err := requestedAccess(input.Access, clients)
	if err != nil {
		return accessPlan{}, err
	}

	plan := accessPlan{email: current.Email, isAdmin: current.IsAdmin}
	if actor.IsAdmin {
		plan.email = strings.TrimSpace(input.Email)
		plan.isAdmin = input.IsAdmin
	}

	for _, id := range clients.IDs() {
		access, ok := current.AccessTo(id)
		if actor.Manages(id) {
			access, ok = requested[id]
		}

		if ok {
			plan.access = append(plan.access, access)
		}
	}

	if err := checkPlan(actor, current, plan, clients); err != nil {
		return accessPlan{}, err
	}

	return plan, nil
}

func planAddition(actor, current domain.Member, input domain.MemberInput, clients domain.Clients) (accessPlan, error) {
	requested, err := requestedAccess(input.Access, clients)
	if err != nil {
		return accessPlan{}, err
	}

	plan := accessPlan{email: current.Email, isAdmin: current.IsAdmin}
	added := false

	for _, id := range clients.IDs() {
		access, ok := current.AccessTo(id)
		if want, asked := requested[id]; asked && actor.Manages(id) {
			access, ok = want, true
			added = true
		}

		if ok {
			plan.access = append(plan.access, access)
		}
	}

	if !added && !actor.IsAdmin {
		return accessPlan{}, domain.ErrNoManagedAccess
	}

	return plan, nil
}

func requestedAccess(list []domain.Access, clients domain.Clients) (map[string]domain.Access, error) {
	requested := make(map[string]domain.Access, len(list))
	for _, access := range list {
		if _, ok := clients.Find(access.App); !ok {
			return nil, fmt.Errorf("%w: %q is not an app", errs.ErrInvalid, access.App)
		}

		if _, dup := requested[access.App]; dup {
			return nil, fmt.Errorf("%w: %s is listed twice", errs.ErrInvalid, access.App)
		}

		requested[access.App] = access
	}

	return requested, nil
}

func checkPlan(actor, current domain.Member, plan accessPlan, clients domain.Clients) error {
	if current.ID == actor.ID {
		if actor.IsAdmin && !plan.isAdmin {
			return domain.ErrSelfAdminRemoval
		}

		for _, id := range clients.IDs() {
			if !actor.IsAdmin && actor.Manages(id) && !planManages(plan, id) {
				return domain.ErrSelfAdminRemoval
			}
		}
	}

	if actor.IsAdmin && current.GoogleSub != nil && !strings.EqualFold(current.Email, plan.email) {
		return fmt.Errorf("%w: %s has already signed in, so their email cannot change; remove them and add the new email instead", errs.ErrConflict, current.Email)
	}

	return nil
}

func planManages(plan accessPlan, app string) bool {
	return slices.ContainsFunc(plan.access, func(access domain.Access) bool {
		return access.App == app && access.IsAdmin
	})
}

func changeEvents(before, after domain.Member, clients domain.Clients) []domain.Event {
	var events []domain.Event
	for _, id := range clients.IDs() {
		_, had := before.AccessTo(id)
		_, has := after.AccessTo(id)

		switch {
		case had && !has:
			events = append(events, domain.AccessRemovedEvent(id, before.Email))
		case had && has && before.AdminOf(id) != after.AdminOf(id):
			events = append(events, domain.AccessUpdatedEvent(id, after.Email, after.AdminOf(id)))
		}
	}

	return events
}

func removalEvents(member domain.Member) []domain.Event {
	events := make([]domain.Event, 0, len(member.Access))
	for _, access := range member.Access {
		events = append(events, domain.AccessRemovedEvent(access.App, member.Email))
	}

	return events
}
