package config

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/internal/envconfig"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	DefaultSyncCron     = "*/5 * * * *"
	DefaultReminderCron = "* * * * *"
	DefaultTravelCron   = "* * * * *"
)

type Config struct {
	envconfig.Base

	SSO      envconfig.SSO
	Sync     SyncConfig
	Reminder ReminderConfig
	Travel   TravelConfig
	Embed    EmbedConfig
}

type SyncConfig struct {
	Schedule   cron.Schedule
	Cooldown   time.Duration
	PastDays   int
	FutureDays int
}

type ReminderConfig struct {
	Schedule cron.Schedule
}

type TravelConfig struct {
	RoutesAPIKey secret.String
	Schedule     cron.Schedule
}

func (c TravelConfig) Enabled() bool {
	return !c.RoutesAPIKey.IsEmpty()
}

type EmbedConfig struct {
	AllowedOrigins []string
	TokenTTL       time.Duration
}

func (c EmbedConfig) Enabled() bool {
	return len(c.AllowedOrigins) > 0
}

func NewFromEnv() (Config, error) {
	env := &envconfig.Reader{}

	cfg := Config{
		Base: envconfig.ReadBase(env),
		Sync: SyncConfig{
			Schedule:   env.Schedule("SYNC_CRON", DefaultSyncCron),
			Cooldown:   env.Duration("SYNC_COOLDOWN", 5*time.Second),
			PastDays:   env.Int("SYNC_PAST_DAYS", 90),
			FutureDays: env.Int("SYNC_FUTURE_DAYS", 365),
		},
		Reminder: ReminderConfig{
			Schedule: env.Schedule("REMINDER_CRON", DefaultReminderCron),
		},
		Travel: TravelConfig{
			RoutesAPIKey: secret.New(env.Optional("ROUTES_API_KEY", "")),
			Schedule:     env.Schedule("TRAVEL_CRON", DefaultTravelCron),
		},
		Embed: EmbedConfig{
			AllowedOrigins: env.List("EMBED_ALLOWED_ORIGINS", nil),
			TokenTTL:       env.Duration("EMBED_TOKEN_TTL", time.Hour),
		},
	}

	cfg.SSO = envconfig.ReadSSO(env, cfg.AppEnv)

	env.Fail(cfg.Validate(cfg.MCP.Enabled || cfg.Embed.Enabled())...)
	env.Fail(cfg.validateSync()...)
	env.Fail(cfg.validateEmbed()...)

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

	if c.Sync.PastDays < 1 {
		errs = append(errs, errors.New("SYNC_PAST_DAYS must be at least 1"))
	}

	if c.Sync.FutureDays < 1 {
		errs = append(errs, errors.New("SYNC_FUTURE_DAYS must be at least 1"))
	}

	return errs
}

func (c Config) validateEmbed() []error {
	var errs []error

	if c.Embed.TokenTTL <= 0 {
		errs = append(errs, errors.New("EMBED_TOKEN_TTL must be positive"))
	}

	for _, origin := range c.Embed.AllowedOrigins {
		if !validOrigin(origin) {
			errs = append(errs, fmt.Errorf("EMBED_ALLOWED_ORIGINS entry %q must be scheme://host[:port]", origin))
		}
	}

	return errs
}

func validOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}

	return (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Host != "" &&
		parsed.User == nil &&
		parsed.Path == "" &&
		parsed.RawQuery == "" &&
		parsed.Fragment == ""
}

func (c Config) GoogleAccountRedirectURL() string {
	return c.PublicURL + "/accounts/google/callback"
}
