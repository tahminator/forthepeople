package google

import (
	"context"
	"strings"
	"time"

	calendarapi "google.golang.org/api/calendar/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
)

func (p *Provider) FreeBusy(ctx context.Context, credentials calendar.Credentials, emails []string, from, to time.Time) (map[string][]calendar.BusyRange, error) {
	if len(emails) == 0 {
		return map[string][]calendar.BusyRange{}, nil
	}

	service, err := p.service(ctx, credentials)
	if err != nil {
		return nil, err
	}

	items := make([]*calendarapi.FreeBusyRequestItem, 0, len(emails))
	for _, email := range emails {
		items = append(items, &calendarapi.FreeBusyRequestItem{Id: email})
	}

	response, err := retry(ctx, func() (*calendarapi.FreeBusyResponse, error) {
		return service.Freebusy.Query(&calendarapi.FreeBusyRequest{
			TimeMin: from.UTC().Format(time.RFC3339),
			TimeMax: to.UTC().Format(time.RFC3339),
			Items:   items,
		}).Context(ctx).Do()
	})
	if err != nil {
		return nil, classify(err)
	}

	result := make(map[string][]calendar.BusyRange, len(response.Calendars))

	for id, entry := range response.Calendars {
		if len(entry.Errors) > 0 {
			continue
		}

		ranges := make([]calendar.BusyRange, 0, len(entry.Busy))

		for _, period := range entry.Busy {
			start, startErr := time.Parse(time.RFC3339, period.Start)
			end, endErr := time.Parse(time.RFC3339, period.End)

			if startErr == nil && endErr == nil {
				ranges = append(ranges, calendar.BusyRange{Start: start, End: end})
			}
		}

		result[strings.ToLower(id)] = ranges
	}

	return result, nil
}
