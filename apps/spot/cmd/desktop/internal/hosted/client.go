package hosted

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	clientPath     = "/api/spotify/client"
	signInPath     = "/api/spotify/mac-sign-ins"
	requestTimeout = 5 * time.Second
	maxBodySize    = 4 << 10
)

type Client struct {
	url  string
	http *http.Client
}

type signIn struct {
	AccessToken string `json:"accessToken"`
}

type spotifyClient struct {
	ClientID string `json:"clientId"`
}

func NewClient(serverURL string) *Client {
	return &Client{url: serverURL, http: &http.Client{Timeout: requestTimeout}}
}

func (c *Client) ClientID(ctx context.Context) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url+clientPath, http.NoBody)
	if err != nil {
		return "", err
	}

	response, err := c.http.Do(request)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("spot's server answered %d", response.StatusCode)
	}

	var client spotifyClient

	if err := json.NewDecoder(io.LimitReader(response.Body, maxBodySize)).Decode(&client); err != nil {
		return "", fmt.Errorf("read spot's server: %w", err)
	}

	return client.ClientID, nil
}

func (c *Client) ReportSignIn(ctx context.Context, access secret.String) error {
	body, err := json.Marshal(signIn{AccessToken: access.Reveal()})
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+signInPath, bytes.NewReader(body))
	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("spot's server answered %d", response.StatusCode)
	}

	return nil
}
