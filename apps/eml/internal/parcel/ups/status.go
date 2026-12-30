package ups

import (
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
)

const outForDeliveryCode = "021"

type trackedPackage struct {
	TrackingNumber string        `json:"trackingNumber"`
	CurrentStatus  packageStatus `json:"currentStatus"`
	Activity       []activity    `json:"activity"`
	DeliveryDate   []struct {
		Type string `json:"type"`
		Date string `json:"date"`
	} `json:"deliveryDate"`
}

type packageStatus struct {
	Type        string `json:"type"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

type activity struct {
	Date      string `json:"date"`
	Time      string `json:"time"`
	GMTDate   string `json:"gmtDate"`
	GMTTime   string `json:"gmtTime"`
	GMTOffset string `json:"gmtOffset"`
	Location  struct {
		Address struct {
			City          string `json:"city"`
			StateProvince string `json:"stateProvince"`
			CountryCode   string `json:"countryCode"`
		} `json:"address"`
	} `json:"location"`
	Status packageStatus `json:"status"`
}

func stageOf(statusType string) domain.PackageStage {
	switch statusType {
	case "":
		return domain.PackageStageUnknown
	case "M", "MV":
		return domain.PackageStageLabel
	case "O":
		return domain.PackageStageOut
	case "D":
		return domain.PackageStageDelivered
	case "X", "RS":
		return domain.PackageStageProblem
	default:
		return domain.PackageStageTransit
	}
}

func (p trackedPackage) stage() domain.PackageStage {
	stage := stageOf(p.CurrentStatus.Type)

	if stage == domain.PackageStageUnknown && len(p.Activity) > 0 {
		stage = stageOf(p.Activity[0].Status.Type)
	}

	outForDelivery := p.CurrentStatus.Code == outForDeliveryCode ||
		strings.Contains(strings.ToLower(p.CurrentStatus.Description), "out for delivery")

	if stage == domain.PackageStageTransit && outForDelivery {
		return domain.PackageStageOut
	}

	return stage
}

func (p trackedPackage) status() domain.PackageStatus {
	return domain.PackageStatus{Stage: p.stage(), EstimatedOn: p.estimatedOn(), Events: p.events()}
}

func (p trackedPackage) estimatedOn() string {
	for _, wanted := range []string{"RDD", "SDD"} {
		for _, delivery := range p.DeliveryDate {
			if delivery.Type != wanted {
				continue
			}

			if day, err := time.Parse("20060102", delivery.Date); err == nil {
				return day.Format(time.DateOnly)
			}
		}
	}

	return ""
}

func (p trackedPackage) events() []domain.PackageEvent {
	events := make([]domain.PackageEvent, 0, len(p.Activity))

	for _, scan := range p.Activity {
		occurredAt, ok := scan.occurredAt()
		description := strings.TrimSpace(scan.Status.Description)

		if !ok || description == "" {
			continue
		}

		place := scan.Location.Address

		events = append(events, domain.PackageEvent{
			Description: description,
			Location:    parcel.Place(place.City, place.StateProvince, place.CountryCode),
			OccurredAt:  occurredAt,
		})
	}

	return parcel.NewestFirst(events)
}

func (a activity) occurredAt() (time.Time, bool) {
	if a.GMTDate != "" && a.GMTTime != "" {
		return parseClock(a.GMTDate, a.GMTTime, "Z")
	}

	if a.GMTOffset != "" {
		return parseClock(a.Date, a.Time, a.GMTOffset)
	}

	return parseClock(a.Date, a.Time, "Z")
}

func parseClock(date, clock, offset string) (time.Time, bool) {
	digits := strings.ReplaceAll(clock, ":", "")

	if len(digits) < 6 {
		digits = strings.Repeat("0", 6-len(digits)) + digits
	}

	parsed, err := time.Parse("20060102150405Z07:00", date+digits+offset)
	if err != nil {
		return time.Time{}, false
	}

	return parsed.UTC(), true
}
