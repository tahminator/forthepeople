package google

import (
	"context"
	"fmt"
	"net/http"
	"time"

	calendarapi "google.golang.org/api/calendar/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

const (
	maxEventResults  = 2500
	orderByStartTime = "startTime"
)

func (p *Provider) SyncEvents(ctx context.Context, credentials calendar.Credentials, calendarID string, request calendar.SyncRequest) (calendar.SyncPage, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return calendar.SyncPage{}, err
	}

	call := service.Events.List(calendarID).SingleEvents(true).MaxResults(maxEventResults).Context(ctx)

	if request.SyncToken == "" {
		call.TimeMin(formatInstant(request.WindowStart)).TimeMax(formatInstant(request.WindowEnd)).ShowDeleted(false)
	} else {
		call.SyncToken(request.SyncToken)
	}

	if request.PageToken != "" {
		call.PageToken(request.PageToken)
	}

	page, err := retry(ctx, func() (*calendarapi.Events, error) {
		return call.Do()
	})
	if err != nil {
		if apiStatus(err) == http.StatusGone {
			return calendar.SyncPage{}, fmt.Errorf("%w: google calendar answered HTTP 410", calendar.ErrSyncExpired)
		}

		return calendar.SyncPage{}, classify(err)
	}

	events, removed, err := newEventMapper(service, calendarID, page.TimeZone, true).page(ctx, page.Items)
	if err != nil {
		return calendar.SyncPage{}, err
	}

	return calendar.SyncPage{
		Events:        events,
		Removed:       removed,
		NextPageToken: page.NextPageToken,
		NextSyncToken: page.NextSyncToken,
	}, nil
}

func (p *Provider) Events(ctx context.Context, credentials calendar.Credentials, calendarID string, from, to time.Time) ([]domain.EventData, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return nil, err
	}

	call := service.Events.List(calendarID).
		SingleEvents(true).
		OrderBy(orderByStartTime).
		TimeMin(formatInstant(from)).
		TimeMax(formatInstant(to)).
		MaxResults(maxEventResults).
		Context(ctx)

	return listEvents(ctx, service, calendarID, call)
}

func (p *Provider) FindByICalUID(ctx context.Context, credentials calendar.Credentials, calendarID, icalUID string) ([]domain.EventData, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return nil, err
	}

	call := service.Events.List(calendarID).ICalUID(icalUID).SingleEvents(true).MaxResults(maxEventResults).Context(ctx)

	return listEvents(ctx, service, calendarID, call)
}

func (p *Provider) Event(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string) (domain.EventData, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return domain.EventData{}, err
	}

	item, err := getEvent(ctx, service, calendarID, eventID)
	if err != nil {
		return domain.EventData{}, classify(err)
	}

	return newEventMapper(service, calendarID, "", true).event(ctx, item)
}

func listEvents(ctx context.Context, service *calendarapi.Service, calendarID string, call *calendarapi.EventsListCall) ([]domain.EventData, error) {
	var mapper *eventMapper

	events := []domain.EventData{}

	for {
		page, err := retry(ctx, func() (*calendarapi.Events, error) {
			return call.Do()
		})
		if err != nil {
			return nil, classify(err)
		}

		if mapper == nil {
			mapper = newEventMapper(service, calendarID, page.TimeZone, true)
		}

		mapped, _, err := mapper.page(ctx, page.Items)
		if err != nil {
			return nil, err
		}

		events = append(events, mapped...)

		if page.NextPageToken == "" {
			return events, nil
		}

		call.PageToken(page.NextPageToken)
	}
}

func getEvent(ctx context.Context, service *calendarapi.Service, calendarID, eventID string) (*calendarapi.Event, error) {
	return retry(ctx, func() (*calendarapi.Event, error) {
		return service.Events.Get(calendarID, eventID).Context(ctx).Do()
	})
}

func formatInstant(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}
