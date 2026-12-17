package service

import (
	"context"
	"fmt"
	"net/mail"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	maxFreeBusyEmails   = 20
	maxFreeBusyWindow   = 62 * 24 * time.Hour
	freeBusyLookupLimit = 4 * time.Second
)

type BusyRange struct {
	Start time.Time
	End   time.Time
}

type GuestBusy struct {
	Email string
	Busy  []BusyRange
}

type FreeBusyService struct {
	access   CalendarOpener
	accounts repository.AccountRepository
	finder   calendar.BusyFinder
}

func NewFreeBusyService(access CalendarOpener, accounts repository.AccountRepository, finder calendar.BusyFinder) *FreeBusyService {
	return &FreeBusyService{access: access, accounts: accounts, finder: finder}
}

func normalizeEmails(emails []string) ([]string, error) {
	seen := make(map[string]struct{}, len(emails))
	normalized := make([]string, 0, len(emails))

	for _, raw := range emails {
		parsed, err := mail.ParseAddress(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("%w: invalid guest email address", errs.ErrInvalid)
		}

		email := strings.ToLower(parsed.Address)
		if _, ok := seen[email]; ok {
			continue
		}

		seen[email] = struct{}{}
		normalized = append(normalized, email)
	}

	if len(normalized) > maxFreeBusyEmails {
		return nil, fmt.Errorf("%w: at most %d guests can be checked", errs.ErrInvalid, maxFreeBusyEmails)
	}

	return normalized, nil
}

func (s *FreeBusyService) Lookup(ctx context.Context, user users.User, emails []string, from, to time.Time) ([]GuestBusy, error) {
	if !to.After(from) || to.Sub(from) > maxFreeBusyWindow {
		return nil, fmt.Errorf("%w: the range must be positive and at most 62 days", errs.ErrInvalid)
	}

	normalized, err := normalizeEmails(emails)
	if err != nil || len(normalized) == 0 {
		return nil, err
	}

	accounts, err := s.accounts.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	merged := s.query(ctx, accounts, normalized, from, to)
	result := make([]GuestBusy, 0, len(normalized))

	for _, email := range normalized {
		busy, ok := merged[email]
		if !ok {
			continue
		}

		ranges := make([]BusyRange, 0, len(busy))
		for _, block := range busy {
			ranges = append(ranges, BusyRange{Start: block.Start, End: block.End})
		}

		sort.Slice(ranges, func(i, j int) bool { return ranges[i].Start.Before(ranges[j].Start) })
		result = append(result, GuestBusy{Email: email, Busy: ranges})
	}

	return result, nil
}

func (s *FreeBusyService) query(ctx context.Context, accounts []domain.Account, emails []string, from, to time.Time) map[string][]calendar.BusyRange {
	lookupCtx, cancel := context.WithTimeout(ctx, freeBusyLookupLimit)
	defer cancel()

	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		merged = make(map[string][]calendar.BusyRange, len(emails))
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
			found, err := s.finder.FreeBusy(lookupCtx, open.Credentials, emails, from, to)
			if err != nil {
				return
			}

			mu.Lock()
			defer mu.Unlock()

			for email, busy := range found {
				if _, ok := merged[email]; !ok || len(busy) > len(merged[email]) {
					merged[email] = busy
				}
			}
		})
	}

	wg.Wait()

	return merged
}
