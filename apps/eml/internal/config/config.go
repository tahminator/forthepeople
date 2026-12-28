package config

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/internal/envconfig"
)

const DefaultSyncCron = "*/5 * * * *"

type Config struct {
	envconfig.Base

	SSO    envconfig.SSO
	CalURL string
	Sync   SyncConfig
}

type SyncConfig struct {
	Schedule   cron.Schedule
	Cooldown   time.Duration
	WindowDays int
	WindowMax  int
}

func NewFromEnv() (Config, error) {
	env := &envconfig.Reader{}

	cfg := Config{
		Base:   envconfig.ReadBase(env),
		CalURL: strings.TrimRight(env.Optional("CAL_URL", ""), "/"),
		Sync: SyncConfig{
			Schedule:   env.Schedule("SYNC_CRON", DefaultSyncCron),
			Cooldown:   env.Duration("SYNC_COOLDOWN", 5*time.Second),
			WindowDays: env.Int("SYNC_WINDOW_DAYS", 90),
			WindowMax:  env.Int("SYNC_WINDOW_MAX", 2000),
		},
	}

	cfg.SSO = envconfig.ReadSSO(env, cfg.AppEnv)

	env.Fail(cfg.Validate(cfg.MCP.Enabled)...)
	env.Fail(cfg.validateSync()...)
	env.Fail(cfg.validateCal()...)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) validateSync() []error {
	var errs []error

	if c.Sync.Cooldown < 0 {
		errs = append(errs, errors.New("SYNC_COOLDOWN must not be negative"))
	}

	if c.Sync.WindowDays < 1 {
		errs = append(errs, errors.New("SYNC_WINDOW_DAYS must be at least 1"))
	}

	if c.Sync.WindowMax < 1 {
		errs = append(errs, errors.New("SYNC_WINDOW_MAX must be at least 1"))
	}

	return errs
}

func (c Config) validateCal() []error {
	if c.CalURL == "" {
		return nil
	}

	parsed, err := url.Parse(c.CalURL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return []error{errors.New("CAL_URL must be an absolute http or https URL such as https://cal.example.com")}
	}

	return nil
}

func (c Config) GoogleMailboxRedirectURL() string {
	return c.PublicURL + "/mailboxes/google/callback"
}

func (c Config) CalRedirectURL() string {
	return c.PublicURL + "/cal/connect/callback"
}

func (c Config) PublicOrigin() string {
	parsed, err := url.Parse(c.PublicURL)
	if err != nil {
		return c.PublicURL
	}

	return parsed.Scheme + "://" + parsed.Host
}
