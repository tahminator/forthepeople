package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	AppConfigPath     = "/internal/app-config"
	devIdentityPrefix = "dev:"
	maxConfigBackoff  = 30 * time.Second
)

type GoogleClient struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

type AppConfig struct {
	App       string        `json:"app"`
	SecretKey string        `json:"secretKey"`
	Google    *GoogleClient `json:"google"`
}

func (c AppConfig) Key() []byte {
	return []byte(c.SecretKey)
}

func (s *SSO) AppConfig(ctx context.Context) (AppConfig, error) {
	identity, err := s.identityToken()
	if err != nil {
		return AppConfig{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.InternalURL+AppConfigPath, nil)
	if err != nil {
		return AppConfig{}, fmt.Errorf("build app config request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+identity)

	body, err := s.do(req)
	if err != nil {
		return AppConfig{}, fmt.Errorf("fetch app config: %w", err)
	}

	var cfg AppConfig
	if err := json.Unmarshal(body, &cfg); err != nil {
		return AppConfig{}, fmt.Errorf("parse app config: %w", err)
	}

	if cfg.App != s.cfg.ClientID || len(cfg.SecretKey) != 32 {
		return AppConfig{}, fmt.Errorf("the sign-in service answered for %q with a %d-character key", cfg.App, len(cfg.SecretKey))
	}

	return cfg, nil
}

func (s *SSO) WaitForAppConfig(ctx context.Context, logger *slog.Logger) (AppConfig, error) {
	backoff := time.Second

	for {
		cfg, err := s.AppConfig(ctx)
		if err == nil {
			return cfg, nil
		}

		logger.WarnContext(ctx, "waiting for the sign-in service to hand out this app's keys", "retry_in", backoff.String(), "err", err)

		if err := s.sleep(ctx, backoff); err != nil {
			return AppConfig{}, err
		}

		backoff = min(backoff*2, maxConfigBackoff)
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c AppConfig) RequireGoogle() (GoogleClient, error) {
	if c.Google == nil || c.Google.ClientID == "" || c.Google.ClientSecret == "" {
		return GoogleClient{}, fmt.Errorf("the sign-in service has no Google client for %s; add it to SSO_GOOGLE_CLIENTS", c.App)
	}

	return *c.Google, nil
}

func (s *SSO) identityToken() (string, error) {
	if s.cfg.DevIdentity {
		return devIdentityPrefix + s.cfg.ClientID, nil
	}

	raw, err := os.ReadFile(s.cfg.IdentityTokenFile)
	if err != nil {
		return "", fmt.Errorf("read the service account token for auth: %w", err)
	}

	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", errors.New("the service account token for auth is empty")
	}

	return token, nil
}
