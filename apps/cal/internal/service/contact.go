package service

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	contactLimit         = 15
	contactLookupTimeout = 2500 * time.Millisecond
	maxContactQuery      = 100
)

type ContactService struct {
	access   CalendarOpener
	accounts repository.AccountRepository
	events   repository.EventRepository
	finder   calendar.ContactFinder
}

func NewContactService(
	access CalendarOpener,
	accounts repository.AccountRepository,
	events repository.EventRepository,
	finder calendar.ContactFinder,
) *ContactService {
	return &ContactService{access: access, accounts: accounts, events: events, finder: finder}
}

func (s *ContactService) Suggest(ctx context.Context, user users.User, query string) ([]domain.Contact, error) {
	query = strings.TrimSpace(query)
	if len(query) > maxContactQuery {
		query = query[:maxContactQuery]
	}

	local, err := s.events.Attendees(ctx, user.ID, query, contactLimit)
	if err != nil {
		return nil, err
	}

	if s.finder == nil || query == "" {
		return local, nil
	}

	accounts, err := s.accounts.List(ctx, user.ID)
	if err != nil {
		return local, nil
	}

	remote := s.remoteContacts(ctx, accounts, query)

	return mergeContacts(local, remote, contactLimit), nil
}

func (s *ContactService) remoteContacts(ctx context.Context, accounts []domain.Account, query string) []domain.Contact {
	lookupCtx, cancel := context.WithTimeout(ctx, contactLookupTimeout)
	defer cancel()

	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		results []domain.Contact
	)

	for _, account := range accounts {
		if account.Status == domain.AccountStatusNeedsReauth {
			continue
		}

		open, err := s.access.For(account)
		if err != nil {
			continue
		}

		wg.Go(func() {
			found, err := s.finder.Contacts(lookupCtx, open.Credentials, query, contactLimit)
			if err != nil || len(found) == 0 {
				return
			}

			mu.Lock()
			results = append(results, found...)
			mu.Unlock()
		})
	}

	wg.Wait()

	return results
}

func mergeContacts(local, remote []domain.Contact, limit int) []domain.Contact {
	merged := make([]domain.Contact, 0, min(len(local)+len(remote), limit))
	seen := make(map[string]int, len(local)+len(remote))

	add := func(contact domain.Contact) {
		key := strings.ToLower(strings.TrimSpace(contact.Email))
		if key == "" {
			return
		}

		if idx, ok := seen[key]; ok {
			if merged[idx].Name == "" && contact.Name != "" {
				merged[idx].Name = contact.Name
			}

			return
		}

		if len(merged) >= limit {
			return
		}

		seen[key] = len(merged)
		merged = append(merged, domain.Contact{Name: contact.Name, Email: contact.Email})
	}

	for _, contact := range local {
		add(contact)
	}

	for _, contact := range remote {
		add(contact)
	}

	return merged
}
