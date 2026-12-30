package spotify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	APIURL = "https://api.spotify.com/v1"

	playAttempts     = 4
	maxErrorBodySize = 4 << 10
)

var (
	ErrInvalidTrack = errors.New("paste a link to a Spotify song")

	trackPattern = regexp.MustCompile(
		`^(?:spotify:track:|https://open\.spotify\.com/(?:intl-[a-z-]+/)?track/)([0-9A-Za-z]{22})(?:[?#].*)?$`,
	)
)

type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Spotify answered %d: %s", e.Status, e.Message)
}

type TokenSource interface {
	AccessToken() (string, error)
}

type Player struct {
	apiURL     string
	tokens     TokenSource
	retryDelay time.Duration
	client     *http.Client
}

func NewPlayer(apiURL string, tokens TokenSource, retryDelay time.Duration) *Player {
	return &Player{
		apiURL:     apiURL,
		tokens:     tokens,
		retryDelay: retryDelay,
		client:     &http.Client{Timeout: requestTimeout},
	}
}

func ParseTrack(link string) (string, error) {
	match := trackPattern.FindStringSubmatch(strings.TrimSpace(link))
	if match == nil {
		return "", ErrInvalidTrack
	}

	return "spotify:track:" + match[1], nil
}

func (p *Player) Play(ctx context.Context, deviceID, link string) error {
	track, err := ParseTrack(link)
	if err != nil {
		return err
	}

	for attempt := 1; ; attempt++ {
		err = p.play(ctx, deviceID, track)

		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound || attempt == playAttempts {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(p.retryDelay):
		}
	}
}

func (p *Player) play(ctx context.Context, deviceID, track string) error {
	token, err := p.tokens.AccessToken()
	if err != nil {
		return err
	}

	body, err := json.Marshal(map[string][]string{"uris": {track}})
	if err != nil {
		return err
	}

	target := p.apiURL + "/me/player/play?" + url.Values{"device_id": {deviceID}}.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(body))
	if err != nil {
		return err
	}

	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")

	response, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("ask Spotify to play: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode < http.StatusBadRequest {
		return nil
	}

	return readAPIError(response)
}

func readAPIError(response *http.Response) error {
	apiErr := &APIError{Status: response.StatusCode, Message: http.StatusText(response.StatusCode)}

	var body struct {
		Error struct {
			Message string `json:"message"`
			Reason  string `json:"reason"`
		} `json:"error"`
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, maxErrorBodySize))
	if err != nil || json.Unmarshal(data, &body) != nil || body.Error.Message == "" {
		return apiErr
	}

	apiErr.Message = body.Error.Message

	if body.Error.Reason != "" {
		apiErr.Message += " (" + body.Error.Reason + ")"
	}

	return apiErr
}
