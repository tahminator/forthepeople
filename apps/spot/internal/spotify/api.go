package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	APIURL = "https://api.spotify.com/v1"

	maxResponseSize   = 1 << 20
	defaultRetryAfter = 5 * time.Second
)

var ErrAccountNotAllowed = fmt.Errorf("%w: this Spotify account isn't on the app's user list", errs.ErrNotAllowed)

type Profile struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

func (p Profile) Name() string {
	if p.DisplayName == "" {
		return p.ID
	}

	return p.DisplayName
}

type Artist struct {
	Name string `json:"name"`
}

type Album struct {
	Name string `json:"name"`
}

type ExternalURLs struct {
	Spotify string `json:"spotify"`
}

type Track struct {
	Name         string       `json:"name"`
	URI          string       `json:"uri"`
	DurationMs   int64        `json:"duration_ms"`
	Artists      []Artist     `json:"artists"`
	Album        Album        `json:"album"`
	ExternalURLs ExternalURLs `json:"external_urls"`
}

type Device struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Active         bool   `json:"is_active"`
	Restricted     bool   `json:"is_restricted"`
	SupportsVolume bool   `json:"supports_volume"`
	VolumePercent  *int   `json:"volume_percent"`
}

type PlayerState struct {
	Playing    bool   `json:"is_playing"`
	ProgressMs int64  `json:"progress_ms"`
	Item       *Track `json:"item"`
	Device     Device `json:"device"`
	Shuffle    bool   `json:"shuffle_state"`
	Repeat     string `json:"repeat_state"`
}

type API struct {
	baseURL string
	client  *http.Client
}

func NewAPI(baseURL string, client *http.Client) *API {
	return &API{baseURL: baseURL, client: client}
}

func (a *API) Profile(ctx context.Context, token secret.String) (Profile, error) {
	var profile Profile

	if _, err := a.get(ctx, "/me", token, &profile); err != nil {
		return Profile{}, fmt.Errorf("get profile: %w", err)
	}

	if profile.ID == "" {
		return Profile{}, fmt.Errorf("get profile: %w: Spotify sent no user", errs.ErrUnavailable)
	}

	return profile, nil
}

func (a *API) PlayerState(ctx context.Context, token secret.String) (*PlayerState, error) {
	var state PlayerState

	found, err := a.get(ctx, "/me/player", token, &state)
	if err != nil {
		return nil, fmt.Errorf("get player state: %w", err)
	}

	if !found || state.Item == nil {
		return nil, nil
	}

	return &state, nil
}

func (a *API) get(ctx context.Context, path string, token secret.String, target any) (bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+path, nil)
	if err != nil {
		return false, err
	}

	request.Header.Set("Authorization", "Bearer "+token.Reveal())

	response, err := a.client.Do(request)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errs.ErrUnavailable, err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode == http.StatusNoContent {
		return false, nil
	}

	if err := statusError(response); err != nil {
		return false, err
	}

	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(target); err != nil {
		return false, fmt.Errorf("%w: read Spotify's answer: %w", errs.ErrUnavailable, err)
	}

	return true, nil
}

func statusError(response *http.Response) error {
	switch {
	case response.StatusCode < http.StatusBadRequest:
		return nil
	case response.StatusCode == http.StatusUnauthorized:
		return ErrRevoked
	case response.StatusCode == http.StatusForbidden:
		return ErrAccountNotAllowed
	case response.StatusCode == http.StatusTooManyRequests:
		return &errs.ThrottledError{RetryAfter: retryAfter(response.Header)}
	}

	return fmt.Errorf("%w: Spotify answered %d", errs.ErrUnavailable, response.StatusCode)
}

func retryAfter(header http.Header) time.Duration {
	seconds, err := strconv.Atoi(header.Get("Retry-After"))
	if err != nil || seconds <= 0 {
		return defaultRetryAfter
	}

	return time.Duration(seconds) * time.Second
}
