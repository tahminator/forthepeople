package config

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/kube"
	"github.com/tahminator/forthepeople/internal/envconfig"
)

var clientID = regexp.MustCompile(`^[a-z]+$`)

type Config struct {
	envconfig.Base

	Google         envconfig.Google
	SecretKey      []byte
	OAuth          envconfig.OAuthServer
	Clients        domain.Clients
	EventsSchedule cron.Schedule
	InternalAddr   string
	DevIdentities  bool
	Namespace      string
}

func NewFromEnv() (Config, error) {
	env := &envconfig.Reader{}
	cfg := Config{Base: envconfig.ReadBase(env)}

	cfg.Google = envconfig.ReadGoogle(env)
	cfg.SecretKey = envconfig.ReadSecretKey(env)
	cfg.OAuth = envconfig.ReadOAuthServer(env)
	cfg.Namespace = env.Optional("SSO_SERVICE_ACCOUNT_NAMESPACE", "production")
	cfg.Clients = readClients(env, cfg.AppEnv, cfg.Namespace)
	cfg.EventsSchedule = env.Schedule("SSO_EVENTS_CRON", "* * * * *")
	cfg.InternalAddr = env.Optional("INTERNAL_HTTP_ADDR", ":8081")
	cfg.DevIdentities = env.Bool("SSO_DEV_IDENTITIES", false)

	if cfg.DevIdentities && cfg.AppEnv != envconfig.Development {
		env.Fail(errors.New("SSO_DEV_IDENTITIES is only allowed with APP_ENV=development"))
	}

	if cfg.InternalAddr == cfg.HTTPAddr {
		env.Fail(errors.New("INTERNAL_HTTP_ADDR must differ from HTTP_ADDR, so the app secrets never share the public listener"))
	}

	env.Fail(cfg.Validate(false)...)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func readClients(env *envconfig.Reader, appEnv envconfig.Environment, namespace string) domain.Clients {
	var clients domain.Clients

	google := env.List("SSO_GOOGLE_CLIENTS", nil)

	for _, entry := range env.List("SSO_CLIENTS", nil) {
		id, rawURL, _ := strings.Cut(entry, "=")
		if !clientID.MatchString(id) {
			env.Fail(fmt.Errorf("SSO_CLIENTS entry %q must look like app=https://app.example.com", entry))

			continue
		}

		if _, dup := clients.Find(id); dup {
			env.Fail(fmt.Errorf("SSO_CLIENTS names %s twice", id))

			continue
		}

		parsed, err := url.Parse(rawURL)
		if err != nil || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" || (parsed.Scheme != "https" && (appEnv == envconfig.Production || parsed.Scheme != "http")) {
			env.Fail(fmt.Errorf("SSO_CLIENTS URL for %s must be an origin with no path, https in production", id))

			continue
		}

		clients = append(clients, domain.Client{ID: id, URL: rawURL, ServiceAccount: kube.ServiceAccount(namespace, id), Google: slices.Contains(google, id)})
	}

	if len(clients) == 0 {
		env.Fail(errors.New("SSO_CLIENTS must name at least one app"))
	}

	return clients
}
