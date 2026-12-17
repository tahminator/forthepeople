package google

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/travel"
	"github.com/tahminator/forthepeople/internal/secret"
)

const placesAutocompleteURL = "https://places.googleapis.com/v1/places:autocomplete"

var _ travel.Places = (*Places)(nil)

type Places struct {
	client   *http.Client
	apiKey   secret.String
	endpoint string
}

func NewPlaces(client *http.Client, apiKey secret.String) *Places {
	return &Places{client: client, apiKey: apiKey, endpoint: placesAutocompleteURL}
}

type autocompleteRequest struct {
	Input string `json:"input"`
}

type formattedText struct {
	Text string `json:"text"`
}

type autocompleteResponse struct {
	Suggestions []struct {
		PlacePrediction *struct {
			Text             formattedText `json:"text"`
			StructuredFormat struct {
				MainText      formattedText `json:"mainText"`
				SecondaryText formattedText `json:"secondaryText"`
			} `json:"structuredFormat"`
		} `json:"placePrediction"`
	} `json:"suggestions"`
}

func (p *Places) Suggest(ctx context.Context, input string) ([]domain.PlaceSuggestion, error) {
	body, err := json.Marshal(autocompleteRequest{Input: input})
	if err != nil {
		return nil, fmt.Errorf("encode autocomplete request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build autocomplete request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Goog-Api-Key", p.apiKey.Reveal())

	response, err := p.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("call places autocomplete: %w", err)
	}

	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBody))

		return nil, fmt.Errorf("places autocomplete returned %d: %s", response.StatusCode, strings.TrimSpace(string(detail)))
	}

	var decoded autocompleteResponse
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("decode autocomplete response: %w", err)
	}

	suggestions := make([]domain.PlaceSuggestion, 0, len(decoded.Suggestions))

	for _, suggestion := range decoded.Suggestions {
		prediction := suggestion.PlacePrediction
		if prediction == nil || prediction.Text.Text == "" {
			continue
		}

		suggestions = append(suggestions, domain.PlaceSuggestion{
			Text:          prediction.Text.Text,
			MainText:      prediction.StructuredFormat.MainText.Text,
			SecondaryText: prediction.StructuredFormat.SecondaryText.Text,
		})
	}

	return suggestions, nil
}
