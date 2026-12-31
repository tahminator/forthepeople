package config

import (
	"github.com/tahminator/forthepeople/internal/envconfig"
	"github.com/tahminator/forthepeople/internal/secret"
)

const SpotifyCallbackPath = "/spotify/callback"

type Config struct {
	envconfig.Base

	Spotify SpotifyConfig
}

type SpotifyConfig struct {
	ClientID     string
	ClientSecret secret.String
}

func NewFromEnv() (Config, error) {
	env := &envconfig.Reader{}
	cfg := Config{
		Base: envconfig.ReadBase(env),
		Spotify: SpotifyConfig{
			ClientID:     env.Required("SPOTIFY_CLIENT_ID"),
			ClientSecret: secret.New(env.Required("SPOTIFY_CLIENT_SECRET")),
		},
	}

	env.Fail(cfg.Validate(cfg.MCP.Enabled)...)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) SpotifyRedirectURL() string {
	return c.PublicURL + SpotifyCallbackPath
}
