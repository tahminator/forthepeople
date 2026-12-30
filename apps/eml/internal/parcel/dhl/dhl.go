package dhl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
	"github.com/tahminator/forthepeople/internal/secret"
)

const productionURL = "https://api-eu.dhl.com"

var _ parcel.Provider = (*Client)(nil)

type Client struct {
	http    *http.Client
	baseURL string
	key     secret.String
}

func NewClient(client *http.Client, key secret.String) *Client {
	return &Client{http: client, baseURL: productionURL, key: key}
}

type trackResponse struct {
	Shipments []shipment `json:"shipments"`
}

type shipment struct {
	Status                  shipmentEvent   `json:"status"`
	EstimatedTimeOfDelivery string          `json:"estimatedTimeOfDelivery"`
	Events                  []shipmentEvent `json:"events"`
}

type shipmentEvent struct {
	Timestamp   string `json:"timestamp"`
	StatusCode  string `json:"statusCode"`
	Status      string `json:"status"`
	Description string `json:"description"`
	Location    struct {
		Address struct {
			AddressLocality string `json:"addressLocality"`
			CountryCode     string `json:"countryCode"`
		} `json:"address"`
	} `json:"location"`
}

func (c *Client) Status(ctx context.Context, number string) (domain.PackageStatus, error) {
	endpoint := c.baseURL + "/track/shipments?" + url.Values{"trackingNumber": {number}}.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return domain.PackageStatus{}, fmt.Errorf("build DHL request: %w", err)
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("DHL-API-Key", c.key.Reveal())

	response, err := c.http.Do(request)
	if err != nil {
		return domain.PackageStatus{}, fmt.Errorf("%w: %w", parcel.ErrUnavailable, err)
	}

	defer func() { _ = response.Body.Close() }()

	var decoded trackResponse

	if err := parcel.Decode(response, &decoded); err != nil {
		return domain.PackageStatus{}, err
	}

	for _, found := range decoded.Shipments {
		if status := found.packageStatus(); status.Stage != domain.PackageStageUnknown {
			return status, nil
		}
	}

	return domain.PackageStatus{}, parcel.ErrNotFound
}

func (e shipmentEvent) text() string {
	if e.Description != "" {
		return e.Description
	}

	return e.Status
}

func (e shipmentEvent) stage() domain.PackageStage {
	switch e.StatusCode {
	case "pre-transit":
		return domain.PackageStageLabel
	case "transit":
		text := strings.ToLower(e.Status + " " + e.Description)

		if strings.Contains(text, "out for delivery") || strings.Contains(text, "with delivery courier") {
			return domain.PackageStageOut
		}

		return domain.PackageStageTransit
	case "delivered":
		return domain.PackageStageDelivered
	case "failure":
		return domain.PackageStageProblem
	default:
		return domain.PackageStageUnknown
	}
}

func (s shipment) packageStatus() domain.PackageStatus {
	events := make([]domain.PackageEvent, 0, len(s.Events))

	for _, event := range s.Events {
		occurredAt, ok := parcel.ParseTime(event.Timestamp)
		if !ok || event.text() == "" {
			continue
		}

		place := event.Location.Address

		events = append(events, domain.PackageEvent{
			Description: event.text(),
			Location:    parcel.Place(place.AddressLocality, place.CountryCode),
			OccurredAt:  occurredAt,
		})
	}

	return domain.PackageStatus{
		Stage:       s.Status.stage(),
		EstimatedOn: parcel.Day(s.EstimatedTimeOfDelivery),
		Events:      parcel.NewestFirst(events),
	}
}
