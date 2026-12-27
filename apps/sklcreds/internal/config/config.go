package config

import "github.com/tahminator/forthepeople/internal/envconfig"

type Config struct {
	envconfig.Base
}

func NewFromEnv() (Config, error) {
	env := &envconfig.Reader{}

	cfg := Config{Base: envconfig.ReadBase(env)}

	env.Fail(cfg.Validate(cfg.MCP.Enabled)...)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
