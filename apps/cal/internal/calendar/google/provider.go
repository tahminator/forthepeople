package google

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	calendarapi "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

const (
	primaryCalendarID    = "primary"
	calendarListPageSize = 250
	maxRetries           = 3
)

var retryBaseWait = time.Second

var (
	_ calendar.Provider         = (*Provider)(nil)
	_ calendar.ContactFinder    = (*Provider)(nil)
	_ calendar.BusyFinder       = (*Provider)(nil)
	_ calendar.TaskProvider     = (*Provider)(nil)
	_ calendar.GoogleAuthorizer = (*OAuth)(nil)
)

type Provider struct {
	oauth     *OAuth
	options   []option.ClientOption
	requestID func() string
}

func NewProvider(oauth *OAuth) *Provider {
	return &Provider{oauth: oauth, requestID: rand.Text}
}

func (p *Provider) clientOptions(ctx context.Context, credentials calendar.Credentials) []option.ClientOption {
	var options []option.ClientOption

	if p.oauth != nil {
		options = append(options, option.WithTokenSource(p.oauth.tokenSource(ctx, credentials.RefreshToken)))
	}

	return append(options, p.options...)
}

func (p *Provider) service(ctx context.Context, credentials calendar.Credentials) (*calendarapi.Service, error) {
	service, err := calendarapi.NewService(ctx, p.clientOptions(ctx, credentials)...)
	if err != nil {
		return nil, fmt.Errorf("create calendar client: %w", err)
	}

	return service, nil
}

func retry[T any](ctx context.Context, fn func() (T, error)) (T, error) {
	wait := retryBaseWait

	for attempt := range maxRetries + 1 {
		result, err := fn()
		if err == nil || attempt == maxRetries || !isRetryable(err) {
			return result, err
		}

		timer := time.NewTimer(wait)

		select {
		case <-ctx.Done():
			timer.Stop()

			var zero T

			return zero, ctx.Err()
		case <-timer.C:
		}

		wait *= 3
	}

	var zero T

	return zero, nil
}

func (p *Provider) Verify(ctx context.Context, credentials calendar.Credentials) (calendar.Identity, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return calendar.Identity{}, err
	}

	entry, err := retry(ctx, func() (*calendarapi.CalendarListEntry, error) {
		return service.CalendarList.Get(primaryCalendarID).Context(ctx).Do()
	})
	if err != nil {
		return calendar.Identity{}, classify(err)
	}

	return calendar.Identity{Email: entry.Id}, nil
}

func (p *Provider) Calendars(ctx context.Context, credentials calendar.Credentials) ([]domain.CalendarUpsert, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return nil, err
	}

	call := service.CalendarList.List().MaxResults(calendarListPageSize).Context(ctx)
	calendars := []domain.CalendarUpsert{}

	for {
		page, err := retry(ctx, func() (*calendarapi.CalendarList, error) {
			return call.Do()
		})
		if err != nil {
			return nil, classify(err)
		}

		for _, entry := range page.Items {
			if entry != nil {
				calendars = append(calendars, calendarUpsert(entry, len(calendars)))
			}
		}

		if page.NextPageToken == "" {
			return calendars, nil
		}

		call.PageToken(page.NextPageToken)
	}
}

func calendarUpsert(entry *calendarapi.CalendarListEntry, position int) domain.CalendarUpsert {
	name := entry.Summary
	if entry.SummaryOverride != "" {
		name = entry.SummaryOverride
	}

	upsert := domain.CalendarUpsert{
		ExternalID: entry.Id,
		Name:       name,
		TimeZone:   entry.TimeZone,
		Color:      entry.BackgroundColor,
		AccessRole: domain.CalendarAccessRole(entry.AccessRole),
		IsPrimary:  entry.Primary,
		Selected:   entry.Selected,
		Position:   position,
	}

	if entry.Description != "" {
		upsert.Description = new(entry.Description)
	}

	return upsert
}
