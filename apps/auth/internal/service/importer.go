package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

type ImportStore interface {
	FindByEmail(ctx context.Context, email string) (domain.Member, error)
	Create(ctx context.Context, email string, isAdmin bool) (users.User, error)
	SetIdentity(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
	AddAccess(ctx context.Context, userID uuid.UUID, access domain.Access) error
}

type Importer struct {
	store  ImportStore
	dryRun bool
}

func NewImporter(store ImportStore, dryRun bool) *Importer {
	return &Importer{store: store, dryRun: dryRun}
}

type importGroup struct {
	email     string
	googleSub *string
	name      *string
	access    []domain.Access
	conflict  string
}

func (i *Importer) Import(ctx context.Context, people []domain.ImportedUser) ([]string, error) {
	groups := groupImported(people)

	var report []string
	conflicts := 0

	for _, group := range groups {
		if group.conflict != "" {
			report = append(report, "conflict: "+group.conflict)
			conflicts++

			continue
		}

		lines, err := i.importGroup(ctx, group)
		if errors.Is(err, errs.ErrConflict) {
			report = append(report, "conflict: "+errs.Detail(err, errs.ErrConflict))
			conflicts++

			continue
		}

		if err != nil {
			return report, err
		}

		report = append(report, lines...)
	}

	report = append(report, fmt.Sprintf("%d people, %d conflicts", len(groups), conflicts))

	if conflicts > 0 {
		return report, fmt.Errorf("%d people were skipped; fix them and run the import again", conflicts)
	}

	return report, nil
}

func groupImported(people []domain.ImportedUser) []importGroup {
	byEmail := map[string]*importGroup{}
	var order []string

	for _, person := range people {
		key := strings.ToLower(strings.TrimSpace(person.Email))

		group, ok := byEmail[key]
		if !ok {
			group = &importGroup{email: strings.TrimSpace(person.Email)}
			byEmail[key] = group
			order = append(order, key)
		}

		if person.GoogleSub != nil {
			if group.googleSub != nil && *group.googleSub != *person.GoogleSub {
				group.conflict = fmt.Sprintf("%s signed in with different Google accounts in different apps", group.email)
			}

			group.googleSub = person.GoogleSub
		}

		if person.Name != nil {
			group.name = person.Name
		}

		group.access = append(group.access, domain.Access{App: person.App, IsAdmin: person.IsAdmin})
	}

	slices.Sort(order)

	emailsBySub := map[string][]string{}
	for _, key := range order {
		if sub := byEmail[key].googleSub; sub != nil {
			emailsBySub[*sub] = append(emailsBySub[*sub], key)
		}
	}

	for _, keys := range emailsBySub {
		if len(keys) < 2 {
			continue
		}

		for _, key := range keys {
			byEmail[key].conflict = fmt.Sprintf("one Google account signed in as %s", strings.Join(keys, " and "))
		}
	}

	groups := make([]importGroup, 0, len(order))
	for _, key := range order {
		groups = append(groups, *byEmail[key])
	}

	return groups
}

func (i *Importer) importGroup(ctx context.Context, group importGroup) ([]string, error) {
	var report []string

	member, err := i.store.FindByEmail(ctx, group.email)
	switch {
	case errors.Is(err, errs.ErrNotFound):
		report = append(report, "create "+group.email)

		if !i.dryRun {
			created, err := i.store.Create(ctx, group.email, false)
			if err != nil {
				return nil, err
			}

			member = domain.Member{User: created}
		}
	case err != nil:
		return nil, err
	}

	if group.googleSub != nil {
		switch {
		case member.GoogleSub != nil && *member.GoogleSub != *group.googleSub:
			return nil, fmt.Errorf("%w: %s already signed in to auth with another Google account", errs.ErrConflict, group.email)
		case member.GoogleSub == nil && !i.dryRun:
			if err := i.store.SetIdentity(ctx, member.ID, *group.googleSub, group.name); err != nil {
				return nil, err
			}
		}
	}

	for _, access := range group.access {
		if _, ok := member.AccessTo(access.App); ok {
			continue
		}

		role := ""
		if access.IsAdmin {
			role = " as admin"
		}

		report = append(report, fmt.Sprintf("give %s access to %s%s", group.email, access.App, role))

		if i.dryRun {
			continue
		}

		if err := i.store.AddAccess(ctx, member.ID, access); err != nil {
			return nil, err
		}
	}

	return report, nil
}
