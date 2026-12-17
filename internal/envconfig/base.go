package envconfig

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
)

type Base struct {
	AppEnv         Environment
	HTTPAddr       string
	DatabaseURL    string
	PublicURL      string
	StaticDir      string
	CookieDomain   string
	CookieSecure   bool
	SessionTTL     time.Duration
	GoogleClientID string
	GoogleSecret   string
	SecretKey      []byte
	Version        string
	MCP            MCPConfig
	Push           PushConfig
}

type MCPConfig struct {
	Enabled         bool
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	GrantMaxAge     time.Duration
	AllowedOrigins  []string
}

type PushConfig struct {
	VAPIDPublicKey  string
	VAPIDPrivateKey string
	VAPIDSubject    string
}

func (c PushConfig) Enabled() bool {
	return c.VAPIDPublicKey != "" && c.VAPIDPrivateKey != "" && c.VAPIDSubject != ""
}

func ReadBase(env *Reader) Base {
	return Base{
		AppEnv:         Environment(env.Optional("APP_ENV", string(Production))),
		HTTPAddr:       env.Optional("HTTP_ADDR", ":8080"),
		DatabaseURL:    env.Required("DATABASE_URL"),
		PublicURL:      env.Required("PUBLIC_URL"),
		StaticDir:      env.Optional("STATIC_DIR", ""),
		CookieDomain:   env.Optional("COOKIE_DOMAIN", ""),
		CookieSecure:   env.Bool("COOKIE_SECURE", true),
		SessionTTL:     env.Duration("SESSION_TTL", 30*24*time.Hour),
		GoogleClientID: env.Required("GOOGLE_CLIENT_ID"),
		GoogleSecret:   env.Required("GOOGLE_CLIENT_SECRET"),
		SecretKey:      []byte(env.Required("SECRET_KEY")),
		Version:        env.Optional("VERSION", ""),
		MCP: MCPConfig{
			Enabled:         env.Bool("MCP_ENABLED", true),
			AccessTokenTTL:  env.Duration("MCP_ACCESS_TOKEN_TTL", time.Hour),
			RefreshTokenTTL: env.Duration("MCP_REFRESH_TOKEN_TTL", 30*24*time.Hour),
			GrantMaxAge:     env.Duration("MCP_GRANT_MAX_AGE", 90*24*time.Hour),
			AllowedOrigins:  env.List("MCP_ALLOWED_ORIGINS", nil),
		},
		Push: PushConfig{
			VAPIDPublicKey:  env.Optional("VAPID_PUBLIC_KEY", ""),
			VAPIDPrivateKey: env.Optional("VAPID_PRIVATE_KEY", ""),
			VAPIDSubject:    env.Optional("VAPID_SUBJECT", ""),
		},
	}
}

func (c Base) Validate(oauthServed bool) []error {
	var errs []error

	if c.AppEnv != Development && c.AppEnv != Production {
		errs = append(errs, fmt.Errorf("APP_ENV must be %q or %q", Development, Production))
	}

	if len(c.SecretKey) != 32 {
		errs = append(errs, errors.New("SECRET_KEY must be exactly 32 characters"))
	}

	errs = append(errs, c.validateMCP(oauthServed)...)
	errs = append(errs, c.validatePush()...)

	if c.AppEnv == Production && c.CookieDomain == "" {
		errs = append(errs, errors.New("COOKIE_DOMAIN is required in production"))
	}

	if c.AppEnv == Production && !c.CookieSecure {
		errs = append(errs, errors.New("COOKIE_SECURE must be true in production"))
	}

	return errs
}

func (c Base) validateMCP(oauthServed bool) []error {
	var errs []error

	if c.MCP.AccessTokenTTL <= 0 || c.MCP.AccessTokenTTL > 24*time.Hour {
		errs = append(errs, errors.New("MCP_ACCESS_TOKEN_TTL must be between 1s and 24h"))
	}

	if c.MCP.RefreshTokenTTL <= 0 || c.MCP.GrantMaxAge <= 0 {
		errs = append(errs, errors.New("MCP_REFRESH_TOKEN_TTL and MCP_GRANT_MAX_AGE must be positive"))
	}

	if c.AppEnv != Production || !oauthServed {
		return errs
	}

	parsed, err := url.Parse(c.PublicURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" {
		errs = append(errs, errors.New("PUBLIC_URL must be an https origin with no path or trailing slash when the MCP server is enabled"))
	}

	return errs
}

func (c Base) validatePush() []error {
	set := 0

	for _, value := range []string{c.Push.VAPIDPublicKey, c.Push.VAPIDPrivateKey, c.Push.VAPIDSubject} {
		if value != "" {
			set++
		}
	}

	if set == 0 {
		return nil
	}

	var errs []error

	if set != 3 {
		errs = append(errs, errors.New("VAPID_PUBLIC_KEY, VAPID_PRIVATE_KEY and VAPID_SUBJECT must be set together or not at all"))
	}

	if c.Push.VAPIDSubject != "" && !strings.HasPrefix(c.Push.VAPIDSubject, "mailto:") && !strings.HasPrefix(c.Push.VAPIDSubject, "https://") {
		errs = append(errs, errors.New("VAPID_SUBJECT must start with mailto: or https://"))
	}

	return errs
}

func (c Base) GoogleRedirectURL() string {
	return c.PublicURL + "/auth/google/callback"
}

func (c Base) OAuthIssuer() string {
	return c.PublicURL
}
