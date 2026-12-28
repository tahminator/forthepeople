package identity

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/internal/errs"
)

const (
	ssoAuthorizePath = "/sso/authorize"
	ssoTokenPath     = "/sso/token"
	ssoLogoutPath    = "/sso/logout"
	ssoLeavePath     = "/sso/leave"
	ssoBodyLimit     = 64 << 10
)

var (
	ErrSSORejected     = errors.New("the sign-in service rejected the request")
	ErrSSOInvalidGrant = fmt.Errorf("%w as invalid_grant", ErrSSORejected)
)

type SSOConfig struct {
	URL               string
	InternalURL       string
	ClientID          string
	RedirectURL       string
	IdentityTokenFile string
	DevIdentity       bool
}

type SSO struct {
	cfg        SSOConfig
	httpClient *http.Client
	now        func() time.Time
	sleep      func(ctx context.Context, d time.Duration) error

	keysMu      sync.Mutex
	keys        map[string][]byte
	keysFetched time.Time
	keysFailed  time.Time
}

func NewSSO(httpClient *http.Client, cfg SSOConfig) *SSO {
	return &SSO{cfg: cfg, httpClient: httpClient, now: time.Now, sleep: sleep, keys: map[string][]byte{}}
}

func (s *SSO) AuthCodeURL(state, nonce, verifier string) string {
	values := url.Values{
		"client_id":             {s.cfg.ClientID},
		"redirect_uri":          {s.cfg.RedirectURL},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {oauth2.S256ChallengeFromVerifier(verifier)},
		"code_challenge_method": {"S256"},
	}

	return s.cfg.URL + ssoAuthorizePath + "?" + values.Encode()
}

type ssoClaims struct {
	GoogleSub     string  `json:"google_sub"`
	Email         string  `json:"email"`
	EmailVerified bool    `json:"email_verified"`
	Name          *string `json:"name"`
	IsAdmin       bool    `json:"is_admin"`
	SessionID     string  `json:"sid"`
	Nonce         string  `json:"nonce"`
}

func (s *SSO) Exchange(ctx context.Context, code, verifier, nonce, sessionProof string) (Claims, error) {
	body, err := s.post(ctx, ssoTokenPath, url.Values{
		"client_id":     {s.cfg.ClientID},
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {s.cfg.RedirectURL},
		"code_verifier": {verifier},
		"session_proof": {sessionProof},
	})
	if err != nil {
		return Claims{}, fmt.Errorf("exchange code: %w", err)
	}

	var parsed ssoClaims
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Claims{}, fmt.Errorf("parse sign-in claims: %w", err)
	}

	if parsed.Nonce == "" || subtle.ConstantTimeCompare([]byte(parsed.Nonce), []byte(nonce)) != 1 {
		return Claims{}, errors.New("sign-in nonce mismatch")
	}

	if parsed.GoogleSub == "" || parsed.Email == "" {
		return Claims{}, errors.New("sign-in claims are missing the subject or email")
	}

	sessionID, err := uuid.Parse(parsed.SessionID)
	if err != nil {
		return Claims{}, fmt.Errorf("parse sign-in session: %w", err)
	}

	return Claims{
		Subject:       parsed.GoogleSub,
		Email:         parsed.Email,
		EmailVerified: parsed.EmailVerified,
		Name:          parsed.Name,
		Access:        &Access{IsAdmin: parsed.IsAdmin},
		SessionID:     &sessionID,
	}, nil
}

func (s *SSO) EndSession(ctx context.Context, sessionProof string) error {
	if _, err := s.post(ctx, ssoLogoutPath, url.Values{"client_id": {s.cfg.ClientID}, "session_proof": {sessionProof}}); err != nil {
		return fmt.Errorf("end sign-in session: %w", err)
	}

	return nil
}

func (s *SSO) Leave(ctx context.Context, sessionProof string) error {
	if _, err := s.post(ctx, ssoLeavePath, url.Values{"client_id": {s.cfg.ClientID}, "session_proof": {sessionProof}}); err != nil {
		return fmt.Errorf("leave %s: %w", s.cfg.ClientID, err)
	}

	return nil
}

func (s *SSO) post(ctx context.Context, path string, form url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.URL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	return s.do(req)
}

func (s *SSO) do(req *http.Request) ([]byte, error) {
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, ssoBodyLimit))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return body, nil
	}

	detail := fmt.Sprintf("%d %s", resp.StatusCode, strings.TrimSpace(string(body)))

	switch {
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError:
		return nil, fmt.Errorf("%w: the sign-in service answered %s", errs.ErrUnavailable, detail)
	case (resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized) && oauthErrorCode(body) == "invalid_grant":
		return nil, fmt.Errorf("%w: %s", ErrSSOInvalidGrant, detail)
	}

	return nil, fmt.Errorf("%w: %s", ErrSSORejected, detail)
}

func oauthErrorCode(body []byte) string {
	var parsed struct {
		Error string `json:"error"`
	}

	if json.Unmarshal(body, &parsed) != nil {
		return ""
	}

	return parsed.Error
}
