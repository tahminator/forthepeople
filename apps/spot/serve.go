package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/internal/config"
	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/handler"
	"github.com/tahminator/forthepeople/apps/spot/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/apps/spot/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/spot/internal/server"
	"github.com/tahminator/forthepeople/apps/spot/internal/service"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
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
	googleTimeout     = 30 * time.Second
	spotifyTimeout    = 15 * time.Second
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 15 * time.Second
	pushTimeout       = 15 * time.Second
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
	connections := postgres.NewConnectionRepository(pool)
	pinger := pgkit.NewPinger(pool)
	oauthRepos := oauthserver.Repositories{
		Clients:        oauthserver.NewOAuthClientRepository(pool),
		Authorizations: oauthserver.NewOAuthAuthorizationRepository(pool),
		Grants:         oauthserver.NewOAuthGrantRepository(pool),
		Tokens:         oauthserver.NewOAuthTokenRepository(pool),
	}

	metrics.WatchDatabase(metricsRepo, pool)

	google, err := identity.NewGoogle(ctx, &http.Client{Timeout: googleTimeout}, cfg.GoogleClientID, cfg.GoogleSecret, cfg.GoogleRedirectURL())
	if err != nil {
		return err
	}

	sealer, err := encryption.New(cfg.SecretKey)
	if err != nil {
		return err
	}

	rateLimiter := ratelimit.NewLimiter(rateLimits)
	authService := session.NewAuthService(userRepo, sessions, google, recorder, cfg.SessionTTL)

	var pushSender pushsub.Sender = push.Disabled{}

	if cfg.Push.Enabled() {
		pushSender = push.NewWebPush(&http.Client{Timeout: pushTimeout}, cfg.Push.VAPIDPublicKey, cfg.Push.VAPIDPrivateKey, cfg.Push.VAPIDSubject)
	}

	pushService := pushsub.NewService(
		pushSubscriptions,
		pushSender,
		pushsub.Config{Enabled: cfg.Push.Enabled(), PublicKey: cfg.Push.VAPIDPublicKey, TestTitle: domain.App, TestURL: "/settings"},
		rateLimiter,
		recorder,
	)
	userService := users.NewService(userRepo)
	spotifyClient := &http.Client{Timeout: spotifyTimeout}
	spotifyAPI := spotify.NewAPI(spotify.APIURL, spotifyClient)
	peopleService := service.NewPeopleService(postgres.NewPeopleRepository(pool), pushService)
	spotifyService := service.NewSpotifyService(
		connections,
		sealer,
		spotify.NewOAuth(spotifyClient, spotify.Endpoint(oauth2.AuthStyleInHeader), cfg.Spotify.ClientID, cfg.Spotify.ClientSecret, cfg.SpotifyRedirectURL()),
		spotifyAPI,
		peopleService,
		time.Now,
	)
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

	webLogin := session.NewAuthHandler(authService, cookies)
	desktopService := service.NewDesktopService(authService, sessions, userRepo, sealer, time.Now)
	handlers := server.Handlers{
		Auth:           webLogin,
		Desktop:        handler.NewDesktopHandler(desktopService, webLogin, cookies),
		Push:           pushsub.NewHandler(pushService),
		Version:        httpkit.NewVersionHandler(cfg.Version),
		Terms:          users.NewMeHandler(userService, domain.TermsUpdatedAt),
		AdminUsers:     users.NewAdminUserHandler(userRepo, userService, domain.TermsUpdatedAt),
		Deletion:       users.NewAccountDeletionHandler(userService, cookies.Cleared),
		Spotify:        handler.NewSpotifyHandler(spotifyService, authService, cookies, peopleService),
		People:         handler.NewPeopleHandler(peopleService),
		OAuthConsent:   oauthserver.NewConsentHandler(oauthService),
		RequireSession: session.RequireSession(api, domain.App, authService),
	}

	if cfg.MCP.Enabled {
		handlers.OAuth = oauthserver.NewHandler(oauthService, rateLimiter)
		handlers.MCP = mcpserver.NewHandler(mcpserver.Deps{
			Verifier: oauthService,
			Playback: spotifyService,
			Player:   service.NewPlayerService(spotifyService, spotifyAPI),
			Limiter:  rateLimiter,
			Recorder: recorder,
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

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpkit.WithOps(httpkit.Observe(mux, recorder, logger, server.RouteGroupOf), httpkit.NewHealthHandler(pinger)),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	return httpkit.Run(ctx, logger, srv, shutdownTimeout)
}
