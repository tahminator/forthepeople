package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/eml/internal/cal"
	"github.com/tahminator/forthepeople/apps/eml/internal/config"
	"github.com/tahminator/forthepeople/apps/eml/internal/encryption"
	"github.com/tahminator/forthepeople/apps/eml/internal/handler"
	"github.com/tahminator/forthepeople/apps/eml/internal/identity"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/discover"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/gmail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/imap"
	"github.com/tahminator/forthepeople/apps/eml/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/oauth"
	"github.com/tahminator/forthepeople/apps/eml/internal/push"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/eml/internal/server"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
)

const (
	googleTimeout     = 30 * time.Second
	mailTimeout       = 15 * time.Second
	discoverTimeout   = 5 * time.Second
	imageTimeout      = 10 * time.Second
	calTimeout        = 10 * time.Second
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

	gmailOAuth, err := gmail.NewOAuth(ctx, &http.Client{Timeout: googleTimeout}, cfg.GoogleClientID, cfg.GoogleSecret, cfg.GoogleMailboxRedirectURL())
	if err != nil {
		return err
	}

	sealer, err := encryption.New(cfg.SecretKey)
	if err != nil {
		return err
	}

	addressPolicy := mail.PublicAddressesOnly

	if cfg.AppEnv == config.Development {
		addressPolicy = mail.AnyAddress
	}

	googleProvider := gmail.NewProvider(gmailOAuth)
	imapProvider := imap.NewProvider(addressPolicy, mailTimeout)

	mailAccess := service.NewMailAccess(
		mailboxes,
		sealer,
		service.MailProviders{Google: googleProvider, IMAP: imapProvider},
	)

	rateLimiter := service.NewRateLimiter(rateLimits)
	mailboxService := service.NewMailboxService(
		mailboxes,
		sealer,
		gmailOAuth,
		service.MailboxProviders{Google: googleProvider, IMAP: imapProvider},
		discover.New(net.DefaultResolver, discover.NewHTTPFetcher(addressPolicy, discoverTimeout)),
		rateLimiter,
	)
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
	userService := service.NewUserService(users, mailboxService, calService)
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
	syncScheduler := service.NewSyncScheduler(syncService, mailboxes, recorder, cfg.Sync.Cron, time.Now)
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
	oauthService := service.NewOAuthService(
		service.OAuthConfig{
			Issuer:          cfg.OAuthIssuer(),
			Resource:        cfg.MCPResource(),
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
		Mailboxes:      handler.NewMailboxHandler(mailboxService, authService, cookies),
		Cal:            handler.NewCalHandler(calService, authService, cookies),
		Threads:        handler.NewThreadHandler(messageService, syncService),
		Drafts:         handler.NewDraftHandler(draftService),
		OAuthConsent:   handler.NewOAuthConsentHandler(oauthService),
		RequireSession: server.RequireSession(api, authService),
	}

	if cfg.MCP.Enabled {
		mcpMessages := newMCPMessages(messageService)
		mcpDrafts := newMCPDrafts(draftService)

		handlers.OAuth = handler.NewOAuthHandler(oauthService, rateLimiter, handler.DefaultOAuthLimits())
		handlers.MCP = mcpserver.NewHandler(mcpserver.Deps{
			Verifier:  oauthService,
			Mailboxes: mailboxes,
			Searcher:  mcpMessages,
			Threads:   mcpMessages,
			Bodies:    mcpMessages,
			Unread:    mcpMessages,
			Drafts:    mcpDrafts,
			Sender:    mcpDrafts,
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
	}

	server.RegisterRoutes(mux, api, handlers)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.WithOps(server.Observe(mux, recorder, logger), handler.NewHealthHandler(pinger)),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	schedulerDone := runScheduler(ctx, logger, syncScheduler)

	serveErr := runServer(ctx, logger, srv)

	stop()
	<-schedulerDone

	return serveErr
}

func runScheduler(ctx context.Context, logger *slog.Logger, scheduler *service.SyncScheduler) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		if err := scheduler.Run(ctx); err != nil {
			logger.Error("sync scheduler stopped", "err", err)
		}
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
