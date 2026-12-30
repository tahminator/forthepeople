package parcel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

const (
	responseLimit = 4 << 20
	maxEvents     = 30
)

var (
	ErrNotFound    = errors.New("the carrier has no updates for this number")
	ErrUnavailable = errors.New("the carrier could not be reached")
)

type Provider interface {
	Status(ctx context.Context, number string) (domain.PackageStatus, error)
}

type Providers map[domain.PackageCarrier]Provider

func Decode(response *http.Response, out any) error {
	if response.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %s answered %d", ErrUnavailable, response.Request.URL.Host, response.StatusCode)
	}

	if err := json.NewDecoder(io.LimitReader(response.Body, responseLimit)).Decode(out); err != nil {
		return fmt.Errorf("%w: decode answer from %s: %w", ErrUnavailable, response.Request.URL.Host, err)
	}

	return nil
}

func ParseTime(value string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC(), true
		}
	}

	return time.Time{}, false
}

func Day(value string) string {
	if len(value) < len(time.DateOnly) {
		return ""
	}

	day := value[:len(time.DateOnly)]

	if _, err := time.Parse(time.DateOnly, day); err != nil {
		return ""
	}

	return day
}

func NewestFirst(events []domain.PackageEvent) []domain.PackageEvent {
	slices.SortStableFunc(events, func(a, b domain.PackageEvent) int {
		return b.OccurredAt.Compare(a.OccurredAt)
	})

	return events[:min(len(events), maxEvents)]
}

func Place(parts ...string) string {
	place := ""

	for _, part := range parts {
		switch {
		case part == "":
		case place == "":
			place = part
		default:
			place += ", " + part
		}
	}

	return place
}
