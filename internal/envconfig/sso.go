package envconfig

import (
	"errors"
	"net/url"
)

const (
	DefaultSSOURL          = "https://auth.tahmid.io"
	DefaultSSOInternalURL  = "http://auth.production.svc:8081"
	DefaultSSOIdentityFile = "/var/run/secrets/tokens/auth"
)

type SSO struct {
	URL               string
	InternalURL       string
	IdentityTokenFile string
	DevIdentity       bool
}

func ReadSSO(env *Reader, appEnv Environment) SSO {
	cfg := SSO{
		URL:               env.Optional("SSO_URL", DefaultSSOURL),
		InternalURL:       env.Optional("SSO_INTERNAL_URL", DefaultSSOInternalURL),
		IdentityTokenFile: env.Optional("SSO_IDENTITY_TOKEN_FILE", DefaultSSOIdentityFile),
		DevIdentity:       env.Bool("SSO_DEV_IDENTITY", false),
	}

	if !origin(cfg.URL, appEnv == Production) {
		env.Fail(errors.New("SSO_URL must be the sign-in service's origin with no path, https in production"))
	}

	if !origin(cfg.InternalURL, false) {
		env.Fail(errors.New("SSO_INTERNAL_URL must be an origin with no path"))
	}

	if cfg.DevIdentity && appEnv != Development {
		env.Fail(errors.New("SSO_DEV_IDENTITY is only allowed with APP_ENV=development"))
	}

	return cfg
}

func origin(raw string, httpsOnly bool) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" {
		return false
	}

	return parsed.Scheme == "https" || (!httpsOnly && parsed.Scheme == "http")
}
