package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/cal"
	"github.com/tahminator/forthepeople/apps/eml/internal/config"
	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/handler"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/discover"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/gmail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/imap"
	"github.com/tahminator/forthepeople/apps/eml/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/eml/internal/server"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/envconfig"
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
	googleTimeout      = 30 * time.Second
	mailTimeout        = 15 * time.Second
	discoverTimeout    = 5 * time.Second
	imageTimeout       = 10 * time.Second
	unsubscribeTimeout = 10 * time.Second
	calTimeout         = 10 * time.Second
	parcelTimeout      = 10 * time.Second
	pushTimeout        = 10 * time.Second
	readHeaderTimeout  = 10 * time.Second
	shutdownTimeout    = 15 * time.Second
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
	mailboxes := postgres.NewMailboxRepository(pool)
	notifications := postgres.NewNotificationRepository(pool)
	folders := postgres.NewFolderRepository(pool)
	syncStates := postgres.NewSyncStateRepository(pool)
	threads := postgres.NewThreadRepository(pool)
	messages := postgres.NewMessageRepository(pool)
	imageSenders := postgres.NewImageSenderRepository(pool)
	drafts := postgres.NewDraftRepository(pool)
	contacts := postgres.NewContactRepository(pool)
	calConnections := postgres.NewCalConnectionRepository(pool)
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

	gmailOAuth, err := gmail.NewOAuth(ctx, &http.Client{Timeout: googleTimeout}, cfg.GoogleClientID, cfg.GoogleSecret, cfg.GoogleMailboxRedirectURL())
	if err != nil {
		return err
	}

	sealer, err := encryption.New(cfg.SecretKey)
	if err != nil {
		return err
	}

	addressPolicy := mail.PublicAddressesOnly

	if cfg.AppEnv == envconfig.Development {
		addressPolicy = mail.AnyAddress
	}

	googleProvider := gmail.NewProvider(gmailOAuth)
	imapProvider := imap.NewProvider(addressPolicy, mailTimeout)

	mailAccess := service.NewMailAccess(
		mailboxes,
		sealer,
		service.MailProviders{Google: googleProvider, IMAP: imapProvider},
	)

	rateLimiter := ratelimit.NewLimiter(rateLimits)
	mailboxService := service.NewMailboxService(
		mailboxes,
		sealer,
		gmailOAuth,
		service.MailboxProviders{Google: googleProvider, IMAP: imapProvider},
		discover.New(net.DefaultResolver, discover.NewHTTPFetcher(addressPolicy, discoverTimeout)),
		rateLimiter,
	)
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
	notificationService := service.NewNotificationService(notifications, pushService)

	var calClient service.CalClient

	if cfg.CalURL != "" {
		calClient = cal.NewClient(cfg.CalURL, &http.Client{Timeout: calTimeout})
	}

	calService := service.NewCalService(
		calConnections,
		mailboxes,
		sealer,
		calClient,
		service.CalConfig{URL: cfg.CalURL, RedirectURL: cfg.CalRedirectURL(), Origin: cfg.PublicOrigin()},
		time.Now,
	)
	userService := users.NewService(userRepo, mailboxService, calService)
	messageService := service.NewMessageService(
		mailboxes,
		folders,
		threads,
		messages,
		imageSenders,
		mailAccess,
		service.NewImageProxy(addressPolicy, imageTimeout),
		recorder,
	)
	syncService := service.NewSyncService(
		mailAccess,
		mailboxes,
		folders,
		syncStates,
		threads,
		messages,
		rateLimiter,
		recorder,
		service.SyncSettings{Cooldown: cfg.Sync.Cooldown, WindowDays: cfg.Sync.WindowDays, WindowMax: cfg.Sync.WindowMax},
		time.Now,
		notificationService,
	)
	syncScheduler := service.NewSyncScheduler(syncService, mailboxes, recorder, cfg.Sync.Schedule, time.Now)
	draftService := service.NewDraftService(service.DraftDependencies{
		Access:    mailAccess,
		Drafts:    drafts,
		Contacts:  contacts,
		Messages:  messages,
		Threads:   threads,
		Folders:   folders,
		Mailboxes: mailboxes,
		Syncer:    syncService,
		Limiter:   rateLimiter,
		Recorder:  recorder,
	})
	draftUploads := service.NewDraftUploadService(draftService, sealer, time.Now)
	unsubscribeService := service.NewUnsubscribeService(service.UnsubscribeDependencies{
		Access:    mailAccess,
		Messages:  messages,
		Folders:   folders,
		Mailboxes: mailboxes,
		Poster:    service.NewHTTPOneClickPoster(addressPolicy, unsubscribeTimeout),
		Limiter:   rateLimiter,
		Recorder:  recorder,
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
	senderLogos := service.NewSenderLogoService(net.DefaultResolver, service.NewHTTPLogoFetcher(addressPolicy, imageTimeout), time.Now)
	cookies := session.CookieConfig{App: domain.App, Domain: cfg.CookieDomain, Secure: cfg.CookieSecure}

	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	handlers := server.Handlers{
		Auth:           session.NewAuthHandler(authService, cookies),
		Push:           pushsub.NewHandler(pushService),
		Notifications:  handler.NewNotificationHandler(notificationService),
		Version:        httpkit.NewVersionHandler(cfg.Version),
		Terms:          users.NewMeHandler(userService, domain.TermsUpdatedAt),
		AdminUsers:     users.NewAdminUserHandler(userRepo, userService, domain.TermsUpdatedAt),
		Deletion:       users.NewAccountDeletionHandler(userService, cookies.Cleared),
		Mailboxes:      handler.NewMailboxHandler(mailboxService, authService, cookies),
		Cal:            handler.NewCalHandler(calService, authService, cookies),
		Threads:        handler.NewThreadHandler(messageService, syncService),
		Unsubscribe:    handler.NewUnsubscribeHandler(unsubscribeService),
		Drafts:         handler.NewDraftHandler(draftService),
		DraftUploads:   handler.NewDraftUploadHandler(draftUploads),
		SenderLogos:    handler.NewSenderLogoHandler(senderLogos),
		Packages:       handler.NewPackageHandler(service.NewPackageService(newParcelProviders(cfg.Parcel), rateLimiter, time.Now)),
		OAuthConsent:   oauthserver.NewConsentHandler(oauthService),
		RequireSession: session.RequireSession(api, domain.App, authService),
	}

	if cfg.MCP.Enabled {
		mcpMessages := newMCPMessages(messageService)
		mcpDrafts := newMCPDrafts(draftService)

		handlers.OAuth = oauthserver.NewHandler(oauthService, rateLimiter)
		handlers.MCP = mcpserver.NewHandler(mcpserver.Deps{
			Verifier:     oauthService,
			Mailboxes:    mailboxes,
			Searcher:     mcpMessages,
			Threads:      mcpMessages,
			Bodies:       mcpMessages,
			Attachments:  mcpMessages,
			Unread:       mcpMessages,
			Drafts:       mcpDrafts,
			Uploads:      draftUploads,
			Sender:       mcpDrafts,
			Unsubscriber: unsubscribeService,
			Organizer:    mcpMessages,
			Limiter:      rateLimiter,
			Recorder:     recorder,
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
		handlers.SPA = httpkit.NewSPA(cfg.StaticDir, httpkit.SPAOptions{})
	}

	server.RegisterRoutes(mux, api, handlers)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpkit.WithOps(httpkit.Observe(mux, recorder, logger, server.RouteGroupOf), httpkit.NewHealthHandler(pinger)),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	schedulerDone := schedule.Start(ctx, syncScheduler.Run)

	serveErr := httpkit.Run(ctx, logger, srv, shutdownTimeout)

	stop()
	<-schedulerDone

	return serveErr
}
