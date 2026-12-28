package config

import (
	"errors"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/internal/envconfig"
)

type Config struct {
	envconfig.Base

	SSO               envconfig.SSO
	SyncSchedule      cron.Schedule
	SyncCooldown      time.Duration
	PlaidCountryCodes []string
}

func NewFromEnv() (Config, error) {
	env := &envconfig.Reader{}

	cfg := Config{
		Base:              envconfig.ReadBase(env),
		SyncSchedule:      env.Schedule("SYNC_CRON", "*/15 * * * *"),
		SyncCooldown:      env.Duration("SYNC_COOLDOWN", 2*time.Minute),
		PlaidCountryCodes: env.List("PLAID_COUNTRY_CODES", []string{"US"}),
	}

	cfg.SSO = envconfig.ReadSSO(env, cfg.AppEnv)

	env.Fail(cfg.Validate(cfg.MCP.Enabled)...)
	if cfg.SyncCooldown < 0 {
		env.Fail(errors.New("SYNC_COOLDOWN must not be negative"))
	}

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) PlaidRedirectURI() string {
	return c.PublicURL + "/connections/oauth"
}
