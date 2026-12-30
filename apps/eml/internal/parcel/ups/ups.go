package ups

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"uuid"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
	"github.com/tahminator/forthepeople/internal/secret"
)

const productionURL = "https://onlinetools.ups.com"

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
		TokenURL:     baseURL + "/security/v1/oauth/token",
		AuthStyle:    oauth2.AuthStyleInHeader,
	}
	authorized := credentials.Client(context.WithValue(context.Background(), oauth2.HTTPClient, client))
	authorized.Timeout = client.Timeout

	return &Client{http: authorized, baseURL: baseURL}
}

type trackResponse struct {
	TrackResponse struct {
		Shipment []struct {
			Package []trackedPackage `json:"package"`
		} `json:"shipment"`
	} `json:"trackResponse"`
}

func (c *Client) Status(ctx context.Context, number string) (domain.PackageStatus, error) {
	endpoint := c.baseURL + "/api/track/v1/details/" + url.PathEscape(number) + "?locale=en_US"

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return domain.PackageStatus{}, fmt.Errorf("build UPS request: %w", err)
	}

	request.Header.Set("transId", uuid.NewV4().String())
	request.Header.Set("transactionSrc", domain.App)

	response, err := c.http.Do(request)
	if err != nil {
		return domain.PackageStatus{}, fmt.Errorf("%w: %w", parcel.ErrUnavailable, err)
	}

	defer func() { _ = response.Body.Close() }()

	var decoded trackResponse

	if err := parcel.Decode(response, &decoded); err != nil {
		return domain.PackageStatus{}, err
	}

	for _, shipment := range decoded.TrackResponse.Shipment {
		for _, tracked := range shipment.Package {
			if tracked.TrackingNumber != "" && tracked.TrackingNumber != number {
				continue
			}

			if status := tracked.status(); status.Stage != domain.PackageStageUnknown {
				return status, nil
			}
		}
	}

	return domain.PackageStatus{}, parcel.ErrNotFound
}
