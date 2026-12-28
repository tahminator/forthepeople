package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/config"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/handler"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/metrics"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/server"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/service"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/oauthserver"
	"github.com/tahminator/forthepeople/internal/pgkit"
	"github.com/tahminator/forthepeople/internal/push"
	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	ssoTimeout        = 10 * time.Second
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

	pool, err := pgkit.Open(ctx, cfg.DatabaseURL, telemetry.NewQueryTracer(recorder, metrics.RepositoryPackage))
	if err != nil {
		return err
	}

	defer pool.Close()

	userRepo := users.NewUserRepository(pool)
	sessions := session.NewSessionRepository(pool)
	metricsRepo := postgres.NewMetricsRepository(pool)
	rateLimits := ratelimit.NewRateLimitRepository(pool)
	pushSubscriptions := pushsub.NewPushSubscriptionRepository(pool)
	credentials := postgres.NewCredentialRepository(pool)
	pinger := pgkit.NewPinger(pool)
	oauthRepos := oauthserver.Repositories{
		Clients:        oauthserver.NewOAuthClientRepository(pool),
		Authorizations: oauthserver.NewOAuthAuthorizationRepository(pool),
		Grants:         oauthserver.NewOAuthGrantRepository(pool),
		Tokens:         oauthserver.NewOAuthTokenRepository(pool),
	}

	metrics.WatchDatabase(metricsRepo, pool)

	startup := httpkit.NewStartup(pinger)
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpkit.WithOps(startup, httpkit.NewHealthHandler(startup)),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	serving := httpkit.Start(ctx, stop, logger, srv, shutdownTimeout)
	defer func() { _ = serving.Stop() }()

	signIn := identity.NewSSO(&http.Client{Timeout: ssoTimeout}, identity.SSOConfig{
		URL:               cfg.SSO.URL,
		InternalURL:       cfg.SSO.InternalURL,
		ClientID:          domain.App,
		RedirectURL:       cfg.LoginCallbackURL(),
		IdentityTokenFile: cfg.SSO.IdentityTokenFile,
		DevIdentity:       cfg.SSO.DevIdentity,
	})

	appConfig, err := signIn.WaitForAppConfig(ctx, logger)
	if err != nil {
		return errors.Join(err, serving.Stop())
	}

	sealer, err := encryption.New(appConfig.Key())
	if err != nil {
		return err
	}

	rateLimiter := ratelimit.NewLimiter(rateLimits)
	authService := session.NewAuthService(userRepo, sessions, signIn, recorder, cfg.SessionTTL)
	pushService := pushsub.NewService(pushSubscriptions, push.Disabled{}, pushsub.Config{Enabled: false}, rateLimiter, recorder)
	userService := users.NewService(userRepo, session.NewAccessLeaver(signIn))
	credentialService := service.NewCredentialService(credentials, sealer, time.Now)
	oauthService := oauthserver.NewService(
		oauthserver.Config{
			App:             domain.App,
			Scopes:          domain.Scopes(),
			Issuer:          cfg.OAuthIssuer(),
			Resources:       server.OAuthResources(cfg.PublicURL),
			AccessTokenTTL:  cfg.MCP.AccessTokenTTL,
			RefreshTokenTTL: cfg.MCP.RefreshTokenTTL,
			GrantMaxAge:     cfg.MCP.GrantMaxAge,
		},
		oauthRepos,
		oauthserver.NewMetadataDocumentFetcher(oauthserver.PublicAddressesOnly),
		recorder,
	)
	cookies := session.CookieConfig{App: domain.App, Domain: cfg.CookieDomain, Secure: cfg.CookieSecure}

	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	handlers := server.Handlers{
		Auth:           session.NewAuthHandler(authService, cookies),
		Push:           pushsub.NewHandler(pushService),
		Version:        httpkit.NewVersionHandler(cfg.Version),
		Terms:          users.NewMeHandler(userService, domain.TermsUpdatedAt),
		Deletion:       users.NewAccountDeletionHandler(userService, cookies.Cleared),
		SSO:            session.NewSSOHandler(signIn, sessions, session.NewAppliedEventRepository(pool), userService, cfg.SSO.URL+"/admin"),
		Credentials:    handler.NewCredentialHandler(credentialService),
		OAuthConsent:   oauthserver.NewConsentHandler(oauthService),
		RequireSession: session.RequireSession(api, domain.App, authService),
	}

	if cfg.MCP.Enabled {
		handlers.OAuth = oauthserver.NewHandler(oauthService, rateLimiter)
		handlers.MCP = mcpserver.NewHandler(mcpserver.Deps{
			Verifier:    oauthService,
			Credentials: credentialService,
			Limiter:     rateLimiter,
			Recorder:    recorder,
			Config: mcpserver.Config{
				ResourceMetadataURL: cfg.PublicURL + oauthserver.MCPResourceMetadataPath,
				AllowedOrigins:      cfg.MCP.AllowedOrigins,
				Version:             cfg.Version,
				CallLimit:           mcpkit.DefaultCallLimit(),
			},
		})
	}

	if cfg.StaticDir != "" {
		handlers.SPA = httpkit.NewSPA(cfg.StaticDir, httpkit.SPAOptions{})
	}

	server.RegisterRoutes(mux, api, handlers)

	startup.Serve(httpkit.Observe(mux, recorder, logger, server.RouteGroupOf))

	return serving.Wait()
}
