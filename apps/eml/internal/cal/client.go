package cal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/secret"
)

const responseLimit = 1 << 20

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string, client *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: client}
}

func (c *Client) Resource() string {
	return c.baseURL + "/api/embeds"
}

type registrationRequest struct {
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
}

type registrationResponse struct {
	ClientID string `json:"client_id"`
}

func (c *Client) Register(ctx context.Context, redirectURI string) (string, error) {
	body, err := json.Marshal(registrationRequest{
		ClientName:              ClientName,
		RedirectURIs:            []string{redirectURI},
		GrantTypes:              []string{"authorization_code", "refresh_token"},
		ResponseTypes:           []string{"code"},
		TokenEndpointAuthMethod: "none",
	})
	if err != nil {
		return "", fmt.Errorf("encode registration: %w", err)
	}

	response, err := c.post(ctx, "/oauth/register", "application/json", bytes.NewReader(body), "")
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusCreated && response.StatusCode != http.StatusOK {
		return "", oauthError(response)
	}

	var registered registrationResponse

	if err := decode(response, &registered); err != nil {
		return "", err
	}

	if registered.ClientID == "" {
		return "", fmt.Errorf("%w: registration returned no client_id", ErrRejected)
	}

	return registered.ClientID, nil
}

func (c *Client) AuthorizeURL(clientID, redirectURI, state, verifier string) string {
	query := url.Values{
		"response_type":         {"code"},
		"client_id":             {clientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {Scope},
		"state":                 {state},
		"code_challenge":        {oauth2.S256ChallengeFromVerifier(verifier)},
		"code_challenge_method": {"S256"},
		"resource":              {c.Resource()},
	}

	return c.baseURL + "/oauth/authorize?" + query.Encode()
}

func (c *Client) Exchange(ctx context.Context, clientID, redirectURI, code, verifier string) (Tokens, error) {
	return c.token(ctx, url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {clientID},
		"redirect_uri":  {redirectURI},
		"code":          {code},
		"code_verifier": {verifier},
		"resource":      {c.Resource()},
	})
}

func (c *Client) Refresh(ctx context.Context, clientID string, refreshToken secret.String) (Tokens, error) {
	return c.token(ctx, url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {clientID},
		"refresh_token": {refreshToken.Reveal()},
		"resource":      {c.Resource()},
	})
}

func (c *Client) Revoke(ctx context.Context, clientID string, refreshToken secret.String) error {
	form := url.Values{
		"client_id":       {clientID},
		"token":           {refreshToken.Reveal()},
		"token_type_hint": {"refresh_token"},
	}

	response, err := c.post(ctx, "/oauth/revoke", "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), "")
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return oauthError(response)
	}

	return nil
}

type embedRequest struct {
	ICalUID      string    `json:"icalUid"`
	AccountEmail string    `json:"accountEmail"`
	Start        time.Time `json:"start"`
	Origin       string    `json:"origin"`
}

type embedResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (c *Client) Mint(ctx context.Context, accessToken secret.String, request EmbedRequest) (domain.CalEmbed, error) {
	body, err := json.Marshal(embedRequest(request))
	if err != nil {
		return domain.CalEmbed{}, fmt.Errorf("encode embed request: %w", err)
	}

	response, err := c.post(ctx, "/api/embeds", "application/json", bytes.NewReader(body), accessToken.Reveal())
	if err != nil {
		return domain.CalEmbed{}, err
	}
	defer func() { _ = response.Body.Close() }()

	switch {
	case response.StatusCode == http.StatusOK || response.StatusCode == http.StatusCreated:
	case response.StatusCode == http.StatusNotFound:
		return domain.CalEmbed{}, ErrNotFound
	case response.StatusCode == http.StatusUnauthorized:
		return domain.CalEmbed{}, ErrUnauthorized
	case response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError:
		return domain.CalEmbed{}, fmt.Errorf("%w: embeds answered %d", ErrUnavailable, response.StatusCode)
	default:
		return domain.CalEmbed{}, fmt.Errorf("%w: embeds answered %d", ErrRejected, response.StatusCode)
	}

	var minted embedResponse

	if err := decode(response, &minted); err != nil {
		return domain.CalEmbed{}, err
	}

	if !strings.HasPrefix(minted.URL, c.baseURL+"/") || minted.ExpiresAt.IsZero() {
		return domain.CalEmbed{}, fmt.Errorf("%w: embed answer is not a cal URL with an expiry", ErrRejected)
	}

	return domain.CalEmbed{URL: minted.URL, ExpiresAt: minted.ExpiresAt}, nil
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	Scope        string `json:"scope"`
}

func (c *Client) token(ctx context.Context, form url.Values) (Tokens, error) {
	response, err := c.post(ctx, "/oauth/token", "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), "")
	if err != nil {
		return Tokens{}, err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return Tokens{}, oauthError(response)
	}

	var issued tokenResponse

	if err := decode(response, &issued); err != nil {
		return Tokens{}, err
	}

	if issued.AccessToken == "" {
		return Tokens{}, fmt.Errorf("%w: token answer has no access_token", ErrRejected)
	}

	return Tokens{
		AccessToken:  secret.New(issued.AccessToken),
		RefreshToken: secret.New(issued.RefreshToken),
		ExpiresIn:    time.Duration(issued.ExpiresIn) * time.Second,
		Scope:        issued.Scope,
	}, nil
}

func (c *Client) post(ctx context.Context, path, contentType string, body io.Reader, bearer string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("build cal request: %w", err)
	}

	request.Header.Set("Content-Type", contentType)
	request.Header.Set("Accept", "application/json")

	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}

	return response, nil
}

type oauthErrorBody struct {
	Error       string `json:"error"`
	Description string `json:"error_description"`
}

func oauthError(response *http.Response) error {
	if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError {
		return fmt.Errorf("%w: answered %d", ErrUnavailable, response.StatusCode)
	}

	var body oauthErrorBody

	_ = json.NewDecoder(io.LimitReader(response.Body, responseLimit)).Decode(&body)

	switch body.Error {
	case "invalid_grant", "invalid_client", "unauthorized_client":
		return fmt.Errorf("%w: %s %s", ErrInvalidGrant, body.Error, body.Description)
	case "slow_down", "temporarily_unavailable":
		return fmt.Errorf("%w: %s", ErrUnavailable, body.Error)
	}

	return fmt.Errorf("%w: answered %d %s %s", ErrRejected, response.StatusCode, body.Error, body.Description)
}

func decode(response *http.Response, out any) error {
	if err := json.NewDecoder(io.LimitReader(response.Body, responseLimit)).Decode(out); err != nil {
		return fmt.Errorf("%w: decode cal answer: %w", ErrRejected, err)
	}

	return nil
}
