package config

import "github.com/tahminator/forthepeople/internal/envconfig"

type Config struct {
	envconfig.Base

	SSO envconfig.SSO
}

func NewFromEnv() (Config, error) {
	env := &envconfig.Reader{}

	cfg := Config{Base: envconfig.ReadBase(env)}
	cfg.SSO = envconfig.ReadSSO(env, cfg.AppEnv)

	env.Fail(cfg.Validate(cfg.MCP.Enabled)...)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
