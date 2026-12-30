package fedex

import (
	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
)

type trackResult struct {
	Error *struct {
		Code string `json:"code"`
	} `json:"error"`
	LatestStatusDetail struct {
		Code        string `json:"code"`
		DerivedCode string `json:"derivedCode"`
	} `json:"latestStatusDetail"`
	DateAndTimes []struct {
		Type     string `json:"type"`
		DateTime string `json:"dateTime"`
	} `json:"dateAndTimes"`
	EstimatedDeliveryTimeWindow deliveryWindow `json:"estimatedDeliveryTimeWindow"`
	StandardTransitTimeWindow   deliveryWindow `json:"standardTransitTimeWindow"`
	ScanEvents                  []scanEvent    `json:"scanEvents"`
}

type deliveryWindow struct {
	Window struct {
		Ends string `json:"ends"`
	} `json:"window"`
}

type scanEvent struct {
	Date                 string  `json:"date"`
	EventDescription     string  `json:"eventDescription"`
	ExceptionDescription string  `json:"exceptionDescription"`
	ScanLocation         address `json:"scanLocation"`
}

type address struct {
	City                string `json:"city"`
	StateOrProvinceCode string `json:"stateOrProvinceCode"`
	CountryCode         string `json:"countryCode"`
}

func stageOf(code string) domain.PackageStage {
	switch code {
	case "":
		return domain.PackageStageUnknown
	case "IN", "OC":
		return domain.PackageStageLabel
	case "OD":
		return domain.PackageStageOut
	case "HL":
		return domain.PackageStagePickup
	case "DL":
		return domain.PackageStageDelivered
	case "CA", "DE", "DY", "RS", "SE":
		return domain.PackageStageProblem
	default:
		return domain.PackageStageTransit
	}
}

func (r trackResult) status() domain.PackageStatus {
	code := r.LatestStatusDetail.DerivedCode

	if code == "" {
		code = r.LatestStatusDetail.Code
	}

	return domain.PackageStatus{Stage: stageOf(code), EstimatedOn: r.estimatedOn(), Events: r.events()}
}

func (r trackResult) estimatedOn() string {
	candidates := []string{r.EstimatedDeliveryTimeWindow.Window.Ends}

	for _, moment := range r.DateAndTimes {
		if moment.Type == "ESTIMATED_DELIVERY" {
			candidates = append(candidates, moment.DateTime)
		}
	}

	candidates = append(candidates, r.StandardTransitTimeWindow.Window.Ends)

	for _, candidate := range candidates {
		if day := parcel.Day(candidate); day != "" {
			return day
		}
	}

	return ""
}

func (r trackResult) events() []domain.PackageEvent {
	events := make([]domain.PackageEvent, 0, len(r.ScanEvents))

	for _, scan := range r.ScanEvents {
		occurredAt, ok := parcel.ParseTime(scan.Date)
		if !ok || scan.EventDescription == "" {
			continue
		}

		description := scan.EventDescription

		if scan.ExceptionDescription != "" && scan.ExceptionDescription != description {
			description += ": " + scan.ExceptionDescription
		}

		events = append(events, domain.PackageEvent{
			Description: description,
			Location:    parcel.Place(scan.ScanLocation.City, scan.ScanLocation.StateOrProvinceCode, scan.ScanLocation.CountryCode),
			OccurredAt:  occurredAt,
		})
	}

	return parcel.NewestFirst(events)
}
