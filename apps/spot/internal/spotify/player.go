package spotify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	searchLimit = 10

	reasonNoActiveDevice  = "NO_ACTIVE_DEVICE"
	reasonPremiumRequired = "PREMIUM_REQUIRED"
)

type Owner struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

type SearchItem struct {
	Name         string       `json:"name"`
	URI          string       `json:"uri"`
	DurationMs   int64        `json:"duration_ms"`
	Artists      []Artist     `json:"artists"`
	Album        Album        `json:"album"`
	Owner        *Owner       `json:"owner"`
	ExternalURLs ExternalURLs `json:"external_urls"`
}

type SearchPage struct {
	Items []*SearchItem `json:"items"`
}

type SearchResults struct {
	Tracks    SearchPage `json:"tracks"`
	Albums    SearchPage `json:"albums"`
	Artists   SearchPage `json:"artists"`
	Playlists SearchPage `json:"playlists"`
}

type playerRequest struct {
	method string
	path   string
	query  url.Values
	body   any
}

type playBody struct {
	URIs       []string `json:"uris,omitempty"`
	ContextURI string   `json:"context_uri,omitempty"`
}

type transferBody struct {
	DeviceIDs []string `json:"device_ids"`
}

type errorBody struct {
	Error struct {
		Reason string `json:"reason"`
	} `json:"error"`
}

func (a *API) Search(ctx context.Context, token secret.String, text string, kinds []domain.MusicKind) (SearchResults, error) {
	names := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		names = append(names, string(kind))
	}

	query := url.Values{"q": {text}, "type": {strings.Join(names, ",")}, "limit": {strconv.Itoa(searchLimit)}}

	var results SearchResults

	if _, err := a.get(ctx, "/search?"+query.Encode(), token, &results); err != nil {
		return SearchResults{}, fmt.Errorf("search: %w", err)
	}

	return results, nil
}

func (a *API) Devices(ctx context.Context, token secret.String) ([]Device, error) {
	var answer struct {
		Devices []Device `json:"devices"`
	}

	if _, err := a.get(ctx, "/me/player/devices", token, &answer); err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}

	return answer.Devices, nil
}

func (a *API) Control(ctx context.Context, token secret.String, command domain.PlayerCommand) error {
	call := newPlayerRequest(command)

	var body io.Reader

	if call.body != nil {
		encoded, err := json.Marshal(call.body)
		if err != nil {
			return fmt.Errorf("encode player command: %w", err)
		}

		body = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, call.method, a.baseURL+call.path+"?"+call.query.Encode(), body)
	if err != nil {
		return err
	}

	request.Header.Set("Authorization", "Bearer "+token.Reveal())

	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := a.client.Do(request)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrUnavailable, err)
	}
	defer func() { _ = response.Body.Close() }()

	return playerError(response)
}

func newPlayerRequest(command domain.PlayerCommand) playerRequest {
	query := url.Values{}

	if command.DeviceID != "" {
		query.Set("device_id", command.DeviceID)
	}

	switch command.Action {
	case domain.ActionPlay:
		request := playerRequest{method: http.MethodPut, path: "/me/player/play", query: query}

		if len(command.TrackURIs) > 0 || command.ContextURI != "" {
			request.body = playBody{URIs: command.TrackURIs, ContextURI: command.ContextURI}
		}

		return request
	case domain.ActionPause:
		return playerRequest{method: http.MethodPut, path: "/me/player/pause", query: query}
	case domain.ActionNext:
		return playerRequest{method: http.MethodPost, path: "/me/player/next", query: query}
	case domain.ActionPrevious:
		return playerRequest{method: http.MethodPost, path: "/me/player/previous", query: query}
	case domain.ActionSeek:
		query.Set("position_ms", strconv.FormatInt(command.Position.Milliseconds(), 10))

		return playerRequest{method: http.MethodPut, path: "/me/player/seek", query: query}
	case domain.ActionVolume:
		query.Set("volume_percent", strconv.Itoa(command.VolumePercent))

		return playerRequest{method: http.MethodPut, path: "/me/player/volume", query: query}
	case domain.ActionShuffle:
		query.Set("state", strconv.FormatBool(command.Shuffle))

		return playerRequest{method: http.MethodPut, path: "/me/player/shuffle", query: query}
	case domain.ActionRepeat:
		query.Set("state", string(command.Repeat))

		return playerRequest{method: http.MethodPut, path: "/me/player/repeat", query: query}
	case domain.ActionQueue:
		query.Set("uri", strings.Join(command.TrackURIs, ","))

		return playerRequest{method: http.MethodPost, path: "/me/player/queue", query: query}
	case domain.ActionTransfer:
		return playerRequest{method: http.MethodPut, path: "/me/player", body: transferBody{DeviceIDs: []string{command.DeviceID}}}
	}

	panic(fmt.Sprintf("unknown player action %d", command.Action))
}

func playerError(response *http.Response) error {
	switch response.StatusCode {
	case http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound:
	default:
		return statusError(response)
	}

	var answer errorBody

	_ = json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(&answer)

	switch {
	case answer.Error.Reason == reasonNoActiveDevice:
		return domain.ErrNoActiveDevice
	case answer.Error.Reason == reasonPremiumRequired:
		return domain.ErrPremiumRequired
	case response.StatusCode != http.StatusForbidden:
		return domain.ErrUnknownTarget
	case answer.Error.Reason != "":
		return domain.ErrPlayerRefused
	}

	return statusError(response)
}
