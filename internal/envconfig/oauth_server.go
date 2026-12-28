package envconfig

import (
	"errors"
	"time"
)

type OAuthServer struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	GrantMaxAge     time.Duration
}

func ReadOAuthServer(env *Reader) OAuthServer {
	cfg := OAuthServer{
		AccessTokenTTL:  env.Duration("MCP_ACCESS_TOKEN_TTL", 10*time.Minute),
		RefreshTokenTTL: env.Duration("MCP_REFRESH_TOKEN_TTL", 30*24*time.Hour),
		GrantMaxAge:     env.Duration("MCP_GRANT_MAX_AGE", 90*24*time.Hour),
	}

	if cfg.AccessTokenTTL <= 0 || cfg.AccessTokenTTL > time.Hour {
		env.Fail(errors.New("MCP_ACCESS_TOKEN_TTL must be between 1s and 1h; apps trust an access token until it expires"))
	}

	if cfg.RefreshTokenTTL <= 0 || cfg.GrantMaxAge <= 0 {
		env.Fail(errors.New("MCP_REFRESH_TOKEN_TTL and MCP_GRANT_MAX_AGE must be positive"))
	}

	return cfg
}
