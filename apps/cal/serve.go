package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	googlecal "github.com/tahminator/forthepeople/apps/cal/internal/calendar/google"
	"github.com/tahminator/forthepeople/apps/cal/internal/config"
	"github.com/tahminator/forthepeople/apps/cal/internal/encryption"
	"github.com/tahminator/forthepeople/apps/cal/internal/handler"
	"github.com/tahminator/forthepeople/apps/cal/internal/identity"
	"github.com/tahminator/forthepeople/apps/cal/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/oauth"
	"github.com/tahminator/forthepeople/apps/cal/internal/push"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/cal/internal/server"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

const (
	googleTimeout     = 30 * time.Second
	pushTimeout       = 10 * time.Second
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

	recorder := metrics.Prometheus{}

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("parse database url: %w", err)
	}

	poolConfig.ConnConfig.Tracer = metrics.NewQueryTracer(recorder)

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	defer pool.Close()

	users := postgres.NewUserRepository(pool)
	sessions := postgres.NewSessionRepository(pool)
	metricsRepo := postgres.NewMetricsRepository(pool)
	rateLimits := postgres.NewRateLimitRepository(pool)
	pushSubscriptions := postgres.NewPushSubscriptionRepository(pool)
	accounts := postgres.NewAccountRepository(pool)
	calendars := postgres.NewCalendarRepository(pool)
	events := postgres.NewEventRepository(pool)
	eventDrafts := postgres.NewEventDraftRepository(pool)
	notifications := postgres.NewEventNotificationRepository(pool)
	pinger := postgres.NewPinger(pool)
	oauthRepos := service.OAuthRepositories{
		Clients:        postgres.NewOAuthClientRepository(pool),
		Authorizations: postgres.NewOAuthAuthorizationRepository(pool),
		Grants:         postgres.NewOAuthGrantRepository(pool),
		Tokens:         postgres.NewOAuthTokenRepository(pool),
	}

	metrics.WatchDatabase(metricsRepo, pool)

	google, err := identity.NewGoogle(ctx, &http.Client{Timeout: googleTimeout}, cfg.GoogleClientID, cfg.GoogleSecret, cfg.GoogleRedirectURL())
	if err != nil {
		return err
	}

	calendarOAuth, err := googlecal.NewOAuth(ctx, &http.Client{Timeout: googleTimeout}, cfg.GoogleClientID, cfg.GoogleSecret, cfg.GoogleAccountRedirectURL())
	if err != nil {
		return err
	}

	sealer, err := encryption.New(cfg.SecretKey)
	if err != nil {
		return err
	}

	googleProvider := googlecal.NewProvider(calendarOAuth)
	calendarAccess := service.NewCalendarAccess(accounts, sealer, googleProvider)

	rateLimiter := service.NewRateLimiter(rateLimits)
	authService := service.NewAuthService(users, sessions, google, recorder, cfg.SessionTTL)

	var pushSender service.PushSender = push.Disabled{}

	if cfg.Push.Enabled() {
		pushSender = push.NewWebPush(&http.Client{Timeout: pushTimeout}, cfg.Push.VAPIDPublicKey, cfg.Push.VAPIDPrivateKey, cfg.Push.VAPIDSubject)
	}

	pushService := service.NewPushService(
		pushSubscriptions,
		pushSender,
		service.PushConfig{Enabled: cfg.Push.Enabled(), PublicKey: cfg.Push.VAPIDPublicKey},
		rateLimiter,
		recorder,
	)
	notificationService := service.NewNotificationService(notifications, pushService)
	syncService := service.NewSyncService(
		calendarAccess,
		accounts,
		calendars,
		events,
		rateLimiter,
		recorder,
		service.SyncSettings{Cooldown: cfg.Sync.Cooldown, PastDays: cfg.Sync.PastDays, FutureDays: cfg.Sync.FutureDays},
		time.Now,
		notificationService,
	)
	syncScheduler := service.NewSyncScheduler(syncService, accounts, recorder, cfg.Sync.Cron, time.Now)
	reminderScheduler := service.NewReminderScheduler(notificationService, cfg.Reminder.Cron, time.Now)
	accountService := service.NewAccountService(accounts, sealer, calendarOAuth, googleProvider, syncService)
	userService := service.NewUserService(users, accountService)
	calendarService := service.NewCalendarService(calendars)
	eventService := service.NewEventService(calendarAccess, accounts, calendars, events, syncService, rateLimiter, recorder)
	draftService := service.NewDraftService(service.DraftDependencies{
		Access:    calendarAccess,
		Accounts:  accounts,
		Calendars: calendars,
		Events:    events,
		Drafts:    eventDrafts,
		Syncer:    syncService,
		Limiter:   rateLimiter,
		Recorder:  recorder,
	})
	contactService := service.NewContactService(calendarAccess, accounts, events, googleProvider)
	freeBusyService := service.NewFreeBusyService(calendarAccess, accounts, googleProvider)
	embedService := service.NewEmbedService(service.EmbedDependencies{
		SecretKey:      cfg.SecretKey,
		PublicURL:      cfg.PublicURL,
		AllowedOrigins: cfg.Embed.AllowedOrigins,
		TokenTTL:       cfg.Embed.TokenTTL,
		Users:          users,
		Accounts:       accounts,
		Calendars:      calendars,
		Events:         events,
		Access:         calendarAccess,
		EventService:   eventService,
		Recorder:       recorder,
	})
	oauthService := service.NewOAuthService(
		service.OAuthConfig{
			Issuer:          cfg.OAuthIssuer(),
			Resource:        cfg.MCPResource(),
			EmbedResource:   cfg.EmbedResource(),
			AccessTokenTTL:  cfg.MCP.AccessTokenTTL,
			RefreshTokenTTL: cfg.MCP.RefreshTokenTTL,
			GrantMaxAge:     cfg.MCP.GrantMaxAge,
		},
		oauthRepos,
		oauth.NewMetadataDocumentFetcher(oauth.PublicAddressesOnly),
		recorder,
	)
	cookies := handler.CookieConfig{Domain: cfg.CookieDomain, Secure: cfg.CookieSecure}

	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	handlers := server.Handlers{
		Auth:           handler.NewAuthHandler(authService, cookies),
		Push:           handler.NewPushHandler(pushService),
		Notifications:  handler.NewNotificationHandler(notificationService),
		Version:        handler.NewVersionHandler(cfg.Version),
		Terms:          handler.NewTermsHandler(userService),
		AdminUsers:     handler.NewAdminUserHandler(users, userService),
		Deletion:       handler.NewAccountDeletionHandler(userService, cookies),
		Accounts:       handler.NewAccountHandler(accountService, authService, cookies),
		Calendars:      handler.NewCalendarHandler(calendarService),
		Events:         handler.NewEventHandler(eventService),
		EventDrafts:    handler.NewEventDraftHandler(draftService),
		Contacts:       handler.NewContactHandler(contactService),
		FreeBusy:       handler.NewFreeBusyHandler(freeBusyService),
		Sync:           handler.NewSyncHandler(syncService),
		Embed:          handler.NewEmbedHandler(embedService, oauthService, cfg.EmbedResource(), rateLimiter),
		OAuthConsent:   handler.NewOAuthConsentHandler(oauthService),
		RequireSession: server.RequireSession(api, authService),
	}

	if cfg.MCP.Enabled || cfg.Embed.Enabled() {
		handlers.OAuth = handler.NewOAuthHandler(oauthService, rateLimiter, handler.DefaultOAuthLimits())
	}

	if cfg.MCP.Enabled {
		mcpEvents := newMCPEvents(eventService)
		mcpDrafts := newMCPDrafts(draftService)

		handlers.MCP = mcpserver.NewHandler(mcpserver.Deps{
			Verifier:  oauthService,
			Accounts:  accountService,
			Calendars: calendarService,
			Events:    mcpEvents,
			Writer:    mcpEvents,
			Drafts:    mcpDrafts,
			Limiter:   rateLimiter,
			Recorder:  recorder,
			Config: mcpserver.Config{
				ResourceMetadataURL: cfg.PublicURL + handler.ResourceMetadataPath,
				PublicURL:           cfg.PublicURL,
				AllowedOrigins:      cfg.MCP.AllowedOrigins,
				Version:             cfg.Version,
				CallLimit:           mcpserver.DefaultCallLimit(),
			},
		})
	}

	if cfg.StaticDir != "" {
		handlers.SPA = server.NewSPA(cfg.StaticDir)

		if cfg.Embed.Enabled() {
			handlers.EmbedPage = server.NewEmbedPage(cfg.StaticDir, cfg.Embed.AllowedOrigins)
		}
	}

	server.RegisterRoutes(mux, api, handlers)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.WithOps(server.Observe(mux, recorder, logger), handler.NewHealthHandler(pinger)),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	schedulersDone := runSchedulers(ctx, logger, syncScheduler, reminderScheduler)

	serveErr := runServer(ctx, logger, srv)

	stop()
	<-schedulersDone

	return serveErr
}

type scheduler interface {
	Run(ctx context.Context) error
}

func runSchedulers(ctx context.Context, logger *slog.Logger, syncScheduler, reminderScheduler scheduler) <-chan struct{} {
	done := make(chan struct{})

	var wg sync.WaitGroup

	start := func(name string, s scheduler) {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if err := s.Run(ctx); err != nil {
				logger.Error("scheduler stopped", "scheduler", name, "err", err)
			}
		}()
	}

	start("sync", syncScheduler)
	start("reminder", reminderScheduler)

	go func() {
		wg.Wait()
		close(done)
	}()

	return done
}

func runServer(ctx context.Context, logger *slog.Logger, srv *http.Server) error {
	errs := make(chan error, 1)

	go func() {
		logger.Info("listening", "addr", srv.Addr)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errs <- fmt.Errorf("serve %s: %w", srv.Addr, err)
		}
	}()

	var serveErr error

	select {
	case <-ctx.Done():
	case serveErr = <-errs:
	}

	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		serveErr = errors.Join(serveErr, fmt.Errorf("shutdown %s: %w", srv.Addr, err))
	}

	return serveErr
}
