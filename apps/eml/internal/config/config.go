package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

type Environment string

const (
	SyncCronOff     = "off"
	DefaultSyncCron = "*/5 * * * *"
)

const (
	Development Environment = "development"
	Production  Environment = "production"
)

type Config struct {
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
	Push           PushConfig
	Sync           SyncConfig
}

type SyncConfig struct {
	Cron       string
	Cooldown   time.Duration
	WindowDays int
	WindowMax  int
}

func (c SyncConfig) Scheduled() bool {
	return c.Cron != SyncCronOff
}

type PushConfig struct {
	VAPIDPublicKey  string
	VAPIDPrivateKey string
	VAPIDSubject    string
}

func (c PushConfig) Enabled() bool {
	return c.VAPIDPublicKey != "" && c.VAPIDPrivateKey != "" && c.VAPIDSubject != ""
}

func NewFromEnv() (Config, error) {
	env := &envReader{}

	cfg := Config{
		AppEnv:         Environment(env.optional("APP_ENV", string(Production))),
		HTTPAddr:       env.optional("HTTP_ADDR", ":8080"),
		DatabaseURL:    env.required("DATABASE_URL"),
		PublicURL:      env.required("PUBLIC_URL"),
		StaticDir:      env.optional("STATIC_DIR", ""),
		CookieDomain:   env.optional("COOKIE_DOMAIN", ""),
		CookieSecure:   env.boolean("COOKIE_SECURE", true),
		SessionTTL:     env.duration("SESSION_TTL", 30*24*time.Hour),
		GoogleClientID: env.required("GOOGLE_CLIENT_ID"),
		GoogleSecret:   env.required("GOOGLE_CLIENT_SECRET"),
		SecretKey:      []byte(env.required("SECRET_KEY")),
		Version:        env.optional("VERSION", ""),
		Push: PushConfig{
			VAPIDPublicKey:  env.optional("VAPID_PUBLIC_KEY", ""),
			VAPIDPrivateKey: env.optional("VAPID_PRIVATE_KEY", ""),
			VAPIDSubject:    env.optional("VAPID_SUBJECT", ""),
		},
		Sync: SyncConfig{
			Cron:       env.optional("SYNC_CRON", DefaultSyncCron),
			Cooldown:   env.duration("SYNC_COOLDOWN", 30*time.Second),
			WindowDays: env.integer("SYNC_WINDOW_DAYS", 90),
			WindowMax:  env.integer("SYNC_WINDOW_MAX", 2000),
		},
	}

	env.errs = append(env.errs, cfg.validate()...)

	if err := errors.Join(env.errs...); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) validate() []error {
	var errs []error

	if c.AppEnv != Development && c.AppEnv != Production {
		errs = append(errs, fmt.Errorf("APP_ENV must be %q or %q", Development, Production))
	}

	if len(c.SecretKey) != 32 {
		errs = append(errs, errors.New("SECRET_KEY must be exactly 32 characters"))
	}

	errs = append(errs, c.validatePush()...)
	errs = append(errs, c.validateSync()...)

	if c.AppEnv == Production && c.CookieDomain == "" {
		errs = append(errs, errors.New("COOKIE_DOMAIN is required in production"))
	}

	if c.AppEnv == Production && !c.CookieSecure {
		errs = append(errs, errors.New("COOKIE_SECURE must be true in production"))
	}

	return errs
}

func (c Config) validateSync() []error {
	var errs []error

	if c.Sync.Cron != SyncCronOff {
		if _, err := cron.ParseStandard(c.Sync.Cron); err != nil {
			errs = append(errs, fmt.Errorf("SYNC_CRON must be a five-field cron expression or %q: %w", SyncCronOff, err))
		}
	}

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

func (c Config) validatePush() []error {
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

func (c Config) GoogleMailboxRedirectURL() string {
	return c.PublicURL + "/mailboxes/google/callback"
}

func (c Config) GoogleRedirectURL() string {
	return c.PublicURL + "/auth/google/callback"
}
