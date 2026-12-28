package main

import (
	"context"
	"crypto/ed25519"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tahminator/forthepeople/apps/auth/internal/config"
	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/handler"
	"github.com/tahminator/forthepeople/apps/auth/internal/kube"
	"github.com/tahminator/forthepeople/apps/auth/internal/metrics"
	"github.com/tahminator/forthepeople/apps/auth/internal/notify"
	"github.com/tahminator/forthepeople/apps/auth/internal/oauthserver"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/auth/internal/server"
	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/pgkit"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/schedule"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	googleTimeout     = 30 * time.Second
	notifyTimeout     = 5 * time.Second
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 15 * time.Second
)

func serve() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.NewFromEnv()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	recorder := metrics.NewPrometheus()

	pool, err := pgkit.Open(ctx, cfg.DatabaseURL, telemetry.NewQueryTracer(recorder, metrics.RepositoryPackage, metrics.OAuthServerPackage))
	if err != nil {
		return err
	}
	defer pool.Close()

	userRepo := users.NewUserRepository(pool)
	sessions := session.NewSessionRepository(pool)
	members := postgres.NewMemberRepository(pool)
	rateLimits := ratelimit.NewRateLimitRepository(pool)
	pinger := pgkit.NewPinger(pool)

	metrics.WatchDatabase(postgres.NewMetricsRepository(pool), pool)

	google, err := identity.NewGoogle(ctx, &http.Client{Timeout: googleTimeout}, cfg.Google.ClientID, cfg.Google.ClientSecret, cfg.LoginCallbackURL())
	if err != nil {
		return err
	}

	sealer, err := encryption.New(cfg.SecretKey)
	if err != nil {
		return err
	}

	signingKey, err := notify.SigningKey(cfg.SecretKey)
	if err != nil {
		return err
	}

	cluster, err := kube.NewInCluster()
	if err != nil {
		logger.Info("app identity from Kubernetes is unavailable", "reason", err.Error())
	}

	rateLimiter := ratelimit.NewLimiter(rateLimits)
	authService := session.NewAuthService(userRepo, sessions, google, recorder, cfg.SessionTTL)
	eventService := service.NewEventService(postgres.NewEventRepository(pool), notify.New(&http.Client{Timeout: notifyTimeout}, signingKey, cfg.PublicURL), cfg.Clients)
	oauthService := oauthserver.NewService(
		oauthserver.Config{
			App:             domain.App,
			Scopes:          cfg.Clients.Scopes(),
			Issuer:          cfg.PublicURL,
			ConsentPath:     domain.ConnectPath,
			Resources:       service.OAuthResources(cfg.Clients),
			AccessTokenTTL:  cfg.OAuth.AccessTokenTTL,
			RefreshTokenTTL: cfg.OAuth.RefreshTokenTTL,
			GrantMaxAge:     cfg.OAuth.GrantMaxAge,
		},
		oauthserver.Repositories{
			Clients:        oauthserver.NewOAuthClientRepository(pool),
			Authorizations: oauthserver.NewOAuthAuthorizationRepository(pool),
			Grants:         oauthserver.NewOAuthGrantRepository(pool),
			Tokens:         oauthserver.NewOAuthTokenRepository(pool),
		},
		oauthserver.Dependencies{
			Fetcher:  oauthserver.NewMetadataDocumentFetcher(oauthserver.PublicAddressesOnly),
			Signer:   service.NewTokenSigner(signingKey),
			Members:  service.NewOAuthMembers(members, cfg.Clients),
			Recorder: recorder,
		},
	)
	accessService := service.NewAccessService(members, eventService, oauthService, cfg.Clients)
	ssoService := service.NewSSOService(service.SSODeps{
		Clients:        cfg.Clients,
		Issuer:         cfg.PublicURL,
		Members:        members,
		Authorizations: postgres.NewAuthorizationRepository(pool),
		Links:          postgres.NewLinkRepository(pool),
		Sessions:       sessions,
		Access:         accessService,
		Events:         eventService,
	})
	appKeys := service.NewAppKeyService(service.AppKeyDeps{
		Keys:     postgres.NewAppKeyRepository(pool),
		Sealer:   sealer,
		Reviewer: kube.NewReviewer(cluster, cfg.Namespace, cfg.DevIdentities),
		Clients:  cfg.Clients,
		Google:   domain.GoogleClient{ClientID: cfg.Google.ClientID, ClientSecret: secret.New(cfg.Google.ClientSecret)},
	})
	cookies := session.CookieConfig{App: domain.App, Domain: cfg.CookieDomain, Secure: cfg.CookieSecure}

	mux := http.NewServeMux()
	api := server.NewAPI(mux)
	handlers := server.Handlers{
		Auth:           session.NewAuthHandler(authService, cookies),
		SSO:            handler.NewSSOHandler(ssoService, rateLimiter),
		Requests:       handler.NewRequestHandler(ssoService),
		Me:             handler.NewMeHandler(accessService, ssoService, cookies.Cleared),
		Admin:          handler.NewAdminHandler(accessService),
		Version:        httpkit.NewVersionHandler(cfg.Version),
		Keys:           handler.Keys(signingKey.Public().(ed25519.PublicKey)),
		OAuth:          oauthserver.NewHandler(oauthService, rateLimiter),
		OAuthConsent:   oauthserver.NewConsentHandler(oauthService),
		RequireSession: session.RequireSession(api, domain.App, authService),
	}

	if cfg.StaticDir != "" {
		handlers.SPA = httpkit.NewSPA(cfg.StaticDir, httpkit.SPAOptions{})
	}

	server.RegisterRoutes(mux, api, handlers)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpkit.WithOps(httpkit.Observe(mux, recorder, logger, server.RouteGroupOf), httpkit.NewHealthHandler(pinger)),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	internal := &http.Server{
		Addr:              cfg.InternalAddr,
		Handler:           httpkit.Observe(server.NewInternalMux(handler.NewAppSecretsHandler(appKeys)), recorder, logger, server.RouteGroupOf),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	loops := schedule.Start(
		ctx,
		func(ctx context.Context) {
			schedule.Run(ctx, cfg.EventsSchedule, time.Now, eventService.RunOnce)
		},
		func(ctx context.Context) {
			if err := httpkit.Run(ctx, logger, internal, shutdownTimeout); err != nil {
				logger.Error("internal listener", "err", err)
				stop()
			}
		},
	)

	err = httpkit.Run(ctx, logger, srv, shutdownTimeout)
	stop()
	<-loops

	return err
}
