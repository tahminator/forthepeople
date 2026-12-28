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

	googlecal "github.com/tahminator/forthepeople/apps/cal/internal/calendar/google"
	"github.com/tahminator/forthepeople/apps/cal/internal/config"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/handler"
	"github.com/tahminator/forthepeople/apps/cal/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/cal/internal/server"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	googletravel "github.com/tahminator/forthepeople/apps/cal/internal/travel/google"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/oauthserver"
	"github.com/tahminator/forthepeople/internal/pgkit"
	"github.com/tahminator/forthepeople/internal/push"
	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/schedule"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	googleTimeout     = 30 * time.Second
	ssoTimeout        = 10 * time.Second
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
	accounts := postgres.NewAccountRepository(pool)
	calendars := postgres.NewCalendarRepository(pool)
	events := postgres.NewEventRepository(pool)
	eventDrafts := postgres.NewEventDraftRepository(pool)
	notifications := postgres.NewEventNotificationRepository(pool)
	trips := postgres.NewTripRepository(pool)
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

	google, err := appConfig.RequireGoogle()
	if err != nil {
		return err
	}

	calendarOAuth, err := googlecal.NewOAuth(ctx, &http.Client{Timeout: googleTimeout}, google.ClientID, google.ClientSecret, cfg.GoogleAccountRedirectURL())
	if err != nil {
		return err
	}

	sealer, err := encryption.New(appConfig.Key())
	if err != nil {
		return err
	}

	googleProvider := googlecal.NewProvider(calendarOAuth)
	calendarAccess := service.NewCalendarAccess(accounts, sealer, googleProvider)

	rateLimiter := ratelimit.NewLimiter(rateLimits)
	authService := session.NewAuthService(userRepo, sessions, signIn, recorder, cfg.SessionTTL)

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
	syncScheduler := service.NewSyncScheduler(syncService, accounts, recorder, cfg.Sync.Schedule, time.Now)
	reminderScheduler := service.NewReminderScheduler(notificationService, cfg.Reminder.Schedule, time.Now)

	var travelProviders service.TravelProviders
	if cfg.Travel.Enabled() {
		travelProviders.Router = googletravel.NewRoutes(&http.Client{Timeout: googleTimeout}, cfg.Travel.RoutesAPIKey)
		travelProviders.Places = googletravel.NewPlaces(&http.Client{Timeout: googleTimeout}, cfg.Travel.RoutesAPIKey)
	}

	travelService := service.NewTravelService(trips, travelProviders, pushService, time.Now)
	travelScheduler := service.NewTravelScheduler(travelService, cfg.Travel.Schedule, time.Now)
	accountService := service.NewAccountService(accounts, sealer, calendarOAuth, googleProvider, syncService)
	userService := users.NewService(userRepo, session.NewAccessLeaver(signIn), accountService)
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
		SecretKey:      appConfig.Key(),
		PublicURL:      cfg.PublicURL,
		AllowedOrigins: cfg.Embed.AllowedOrigins,
		TokenTTL:       cfg.Embed.TokenTTL,
		Users:          userRepo,
		Accounts:       accounts,
		Calendars:      calendars,
		Events:         events,
		Access:         calendarAccess,
		EventService:   eventService,
		Recorder:       recorder,
	})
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
		Notifications:  handler.NewNotificationHandler(notificationService),
		Travel:         handler.NewTravelHandler(travelService),
		Version:        httpkit.NewVersionHandler(cfg.Version),
		Terms:          users.NewMeHandler(userService, domain.TermsUpdatedAt),
		Deletion:       users.NewAccountDeletionHandler(userService, cookies.Cleared),
		SSO:            session.NewSSOHandler(signIn, sessions, session.NewAppliedEventRepository(pool), userService, cfg.SSO.URL+"/admin"),
		Accounts:       handler.NewAccountHandler(accountService, authService, cookies),
		Calendars:      handler.NewCalendarHandler(calendarService),
		Events:         handler.NewEventHandler(eventService),
		EventDrafts:    handler.NewEventDraftHandler(draftService),
		Contacts:       handler.NewContactHandler(contactService),
		FreeBusy:       handler.NewFreeBusyHandler(freeBusyService),
		Sync:           handler.NewSyncHandler(syncService),
		Embed:          handler.NewEmbedHandler(embedService, oauthService, server.EmbedResource(cfg.PublicURL), rateLimiter),
		OAuthConsent:   oauthserver.NewConsentHandler(oauthService),
		RequireSession: session.RequireSession(api, domain.App, authService),
	}

	if cfg.MCP.Enabled || cfg.Embed.Enabled() {
		handlers.OAuth = oauthserver.NewHandler(oauthService, rateLimiter)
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
				ResourceMetadataURL: cfg.PublicURL + oauthserver.MCPResourceMetadataPath,
				PublicURL:           cfg.PublicURL,
				AllowedOrigins:      cfg.MCP.AllowedOrigins,
				Version:             cfg.Version,
				CallLimit:           mcpkit.DefaultCallLimit(),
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

	schedulersDone := schedule.Start(ctx, syncScheduler.Run, reminderScheduler.Run, travelScheduler.Run)

	startup.Serve(httpkit.Observe(mux, recorder, logger, server.RouteGroupOf))

	serveErr := serving.Wait()

	<-schedulersDone

	return serveErr
}
