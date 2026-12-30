package fedex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
	"github.com/tahminator/forthepeople/internal/secret"
)

const productionURL = "https://apis.fedex.com"

var _ parcel.Provider = (*Client)(nil)

type Client struct {
	http    *http.Client
	baseURL string
}

func NewClient(client *http.Client, clientID string, clientSecret secret.String) *Client {
	return newClient(client, productionURL, clientID, clientSecret)
}

func newClient(client *http.Client, baseURL, clientID string, clientSecret secret.String) *Client {
	credentials := clientcredentials.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret.Reveal(),
		TokenURL:     baseURL + "/oauth/token",
		AuthStyle:    oauth2.AuthStyleInParams,
	}
	authorized := credentials.Client(context.WithValue(context.Background(), oauth2.HTTPClient, client))
	authorized.Timeout = client.Timeout

	return &Client{http: authorized, baseURL: baseURL}
}

type trackRequest struct {
	IncludeDetailedScans bool           `json:"includeDetailedScans"`
	TrackingInfo         []trackingInfo `json:"trackingInfo"`
}

type trackingInfo struct {
	TrackingNumberInfo trackingNumberInfo `json:"trackingNumberInfo"`
}

type trackingNumberInfo struct {
	TrackingNumber string `json:"trackingNumber"`
}

type trackResponse struct {
	Output struct {
		CompleteTrackResults []struct {
			TrackResults []trackResult `json:"trackResults"`
		} `json:"completeTrackResults"`
	} `json:"output"`
}

func (c *Client) Status(ctx context.Context, number string) (domain.PackageStatus, error) {
	body, err := json.Marshal(trackRequest{
		IncludeDetailedScans: true,
		TrackingInfo:         []trackingInfo{{TrackingNumberInfo: trackingNumberInfo{TrackingNumber: number}}},
	})
	if err != nil {
		return domain.PackageStatus{}, fmt.Errorf("encode FedEx request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/track/v1/trackingnumbers", bytes.NewReader(body))
	if err != nil {
		return domain.PackageStatus{}, fmt.Errorf("build FedEx request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Locale", "en_US")

	response, err := c.http.Do(request)
	if err != nil {
		return domain.PackageStatus{}, fmt.Errorf("%w: %w", parcel.ErrUnavailable, err)
	}

	defer func() { _ = response.Body.Close() }()

	var decoded trackResponse

	if err := parcel.Decode(response, &decoded); err != nil {
		return domain.PackageStatus{}, err
	}

	return decoded.newestStatus()
}

func (r trackResponse) newestStatus() (domain.PackageStatus, error) {
	var newest *domain.PackageStatus

	for _, complete := range r.Output.CompleteTrackResults {
		for _, result := range complete.TrackResults {
			if result.Error != nil {
				if strings.HasSuffix(result.Error.Code, ".NOTFOUND") {
					continue
				}

				return domain.PackageStatus{}, fmt.Errorf("%w: FedEx answered %s", parcel.ErrUnavailable, result.Error.Code)
			}

			status := result.status()

			if newest == nil || newerThan(status, *newest) {
				newest = &status
			}
		}
	}

	if newest == nil || newest.Stage == domain.PackageStageUnknown {
		return domain.PackageStatus{}, parcel.ErrNotFound
	}

	return *newest, nil
}

func newerThan(a, b domain.PackageStatus) bool {
	if len(a.Events) == 0 || len(b.Events) == 0 {
		return len(a.Events) > len(b.Events)
	}

	return a.Events[0].OccurredAt.After(b.Events[0].OccurredAt)
}
