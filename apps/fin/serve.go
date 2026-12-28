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

	"github.com/tahminator/forthepeople/apps/fin/internal/cardart"
	"github.com/tahminator/forthepeople/apps/fin/internal/config"
	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/geocode"
	"github.com/tahminator/forthepeople/apps/fin/internal/handler"
	"github.com/tahminator/forthepeople/apps/fin/internal/importer"
	"github.com/tahminator/forthepeople/apps/fin/internal/marketdata"
	"github.com/tahminator/forthepeople/apps/fin/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/fin/internal/metrics"
	"github.com/tahminator/forthepeople/apps/fin/internal/provider/plaid"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/fin/internal/server"
	"github.com/tahminator/forthepeople/apps/fin/internal/service"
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
	providerTimeout   = 30 * time.Second
	cardArtTimeout    = 10 * time.Second
	geocodeTimeout    = 10 * time.Second
	marketDataTimeout = 20 * time.Second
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

	httpClient := &http.Client{Timeout: providerTimeout}
	recorder := metrics.NewPrometheus()

	pool, err := pgkit.Open(ctx, cfg.DatabaseURL, telemetry.NewQueryTracer(recorder, metrics.RepositoryPackage))
	if err != nil {
		return err
	}

	defer pool.Close()

	startup := httpkit.NewStartup(pgkit.NewPinger(pool))
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpkit.WithOps(startup, httpkit.NewHealthHandler(startup)),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	serving := httpkit.Start(ctx, stop, logger, srv, shutdownTimeout)
	defer func() { _ = serving.Stop() }()

	signIn := identity.NewSSO(httpClient, identity.SSOConfig{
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

	cipher, err := encryption.New(appConfig.Key())
	if err != nil {
		return err
	}

	userRepo := postgres.NewUserRepository(pool)
	sessions := session.NewSessionRepository(pool)
	credentials := postgres.NewCredentialRepository(pool, cipher)
	connections := postgres.NewConnectionRepository(pool)
	accounts := postgres.NewAccountRepository(pool)
	transactions := postgres.NewTransactionRepository(pool)
	investments := postgres.NewInvestmentRepository(pool)
	recurringStreams := postgres.NewRecurringStreamRepository(pool)
	summary := postgres.NewSummaryRepository(pool)
	metricsRepo := postgres.NewMetricsRepository(pool)
	rateLimits := ratelimit.NewRateLimitRepository(pool)
	budgets := postgres.NewBudgetRepository(pool)
	budgetAlerts := postgres.NewBudgetAlertRepository(pool)
	pushSubscriptions := pushsub.NewPushSubscriptionRepository(pool)
	geocodes := postgres.NewGeocodeRepository(pool)
	oauthRepos := oauthserver.Repositories{
		Clients:        oauthserver.NewOAuthClientRepository(pool),
		Authorizations: oauthserver.NewOAuthAuthorizationRepository(pool),
		Grants:         oauthserver.NewOAuthGrantRepository(pool),
		Tokens:         oauthserver.NewOAuthTokenRepository(pool),
	}

	metrics.WatchDatabase(metricsRepo, pool)

	accountProvider := plaid.New(httpClient, recorder, cfg.PlaidCountryCodes)

	rateLimiter := ratelimit.NewLimiter(rateLimits)
	authService := session.NewAuthService(userRepo, sessions, signIn, recorder, cfg.SessionTTL)
	cardArtService := service.NewCardArtService(accounts, cardart.NewOpenCard(&http.Client{Timeout: cardArtTimeout}))

	var pushSender pushsub.Sender = push.Disabled{}

	if cfg.Push.Enabled() {
		pushSender = push.NewWebPush(&http.Client{Timeout: pushTimeout}, cfg.Push.VAPIDPublicKey, cfg.Push.VAPIDPrivateKey, cfg.Push.VAPIDSubject)
	}

	pushService := pushsub.NewService(
		pushSubscriptions,
		pushSender,
		pushsub.Config{Enabled: cfg.Push.Enabled(), PublicKey: cfg.Push.VAPIDPublicKey, TestTitle: domain.App, TestURL: "/budgets"},
		rateLimiter,
		recorder,
	)
	geocodeService := service.NewGeocodeService(geocodes, geocode.NewNominatim(&http.Client{Timeout: geocodeTimeout}), logger)
	customCategories := postgres.NewCustomCategoryRepository(pool)
	budgetService := service.NewBudgetService(budgets, budgetAlerts, customCategories, pushService, recorder)
	customCategoryService := service.NewCustomCategoryService(customCategories, budgetService)
	connectionService := service.NewConnectionService(
		service.ConnectionRepositories{
			Credentials:  credentials,
			Connections:  connections,
			Accounts:     accounts,
			Transactions: transactions,
			Investments:  investments,
			Recurring:    recurringStreams,
		},
		accountProvider,
		cardArtService,
		cipher,
		recorder,
		service.SyncCooldown{Limiter: rateLimiter, Window: cfg.SyncCooldown},
		cfg.PlaidRedirectURI(),
		budgetService,
		geocodeService,
	)
	subscriptionService := service.NewSubscriptionService(recurringStreams, transactions)
	notificationService := service.NewNotificationService(connections, budgets, budgetAlerts)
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
	scheduler := service.NewSyncScheduler(cfg.SyncSchedule, connections, connectionService, recorder, logger)
	marketData := marketdata.NewAlpaca(&http.Client{Timeout: marketDataTimeout})
	portfolioService := service.NewPortfolioService(investments, credentials, marketData)
	credentialService := service.NewCredentialService(credentials, connections, accountProvider, marketData, cfg.PlaidRedirectURI())
	userService := service.NewUserService(userRepo, session.NewAccessLeaver(signIn), connectionService)
	cookies := session.CookieConfig{App: domain.App, Domain: cfg.CookieDomain, Secure: cfg.CookieSecure}

	transactionService := service.NewTransactionService(transactions, budgetService)
	importService := service.NewTransactionImportService(
		accounts,
		connections,
		transactions,
		postgres.NewTransactionImportRepository(pool),
		importer.Default(),
	)
	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	handlers := server.Handlers{
		Auth:           session.NewAuthHandler(authService, cookies),
		Summary:        handler.NewSummaryHandler(summary),
		Connections:    handler.NewConnectionHandler(connections, connectionService),
		Accounts:       handler.NewAccountHandler(accounts),
		Imports:        handler.NewTransactionImportHandler(importService),
		CardArt:        handler.NewCardArtHandler(cardArtService),
		Transactions:   handler.NewTransactionHandler(transactions, transactionService, subscriptionService),
		Subscriptions:  handler.NewSubscriptionHandler(recurringStreams, subscriptionService),
		Investments:    handler.NewInvestmentHandler(investments, portfolioService),
		Notifications:  handler.NewNotificationHandler(notificationService),
		Budgets:        handler.NewBudgetHandler(budgetService),
		Categories:     handler.NewCustomCategoryHandler(customCategoryService),
		Push:           pushsub.NewHandler(pushService),
		Version:        httpkit.NewVersionHandler(cfg.Version),
		OAuthConsent:   oauthserver.NewConsentHandler(oauthService),
		ProviderKeys:   handler.NewProviderKeysHandler(credentials, credentialService),
		Terms:          users.NewMeHandler(userService, domain.TermsUpdatedAt),
		AdminUsers:     handler.NewAdminUserHandler(userRepo, userService),
		Deletion:       handler.NewAccountDeletionHandler(userService, cookies),
		SSO:            session.NewSSOHandler(signIn, sessions, session.NewAppliedEventRepository(pool), userService, cfg.SSO.URL+"/admin"),
		RequireSession: session.RequireSession(api, domain.App, authService),
	}

	if cfg.MCP.Enabled {
		handlers.OAuth = oauthserver.NewHandler(oauthService, rateLimiter)
		handlers.MCP = mcpserver.NewHandler(mcpserver.Deps{
			Verifier:      oauthService,
			Connections:   connections,
			Accounts:      accounts,
			Balances:      summary,
			Transactions:  postgres.NewTransactionQueryRepository(pool),
			Investments:   investments,
			Recurring:     recurringStreams,
			Portfolio:     portfolioService,
			Categories:    transactionService,
			Budgets:       budgetService,
			Subscriptions: subscriptionService,
			Syncer:        connectionService,
			Limiter:       rateLimiter,
			Recorder:      recorder,
			Config: mcpserver.Config{
				ResourceMetadataURL: cfg.PublicURL + oauthserver.MCPResourceMetadataPath,
				AllowedOrigins:      cfg.MCP.AllowedOrigins,
				Version:             cfg.Version,
				CallLimit:           mcpkit.DefaultCallLimit(),
			},
		})
	}

	if cfg.StaticDir != "" {
		handlers.SPA = server.NewSPA(cfg.StaticDir)
	}

	server.RegisterRoutes(mux, api, handlers)

	loops := []func(ctx context.Context){scheduler.Run}

	if cfg.SyncSchedule != nil {
		loops = append(loops, geocodeService.Run)
	}

	loopsDone := schedule.Start(ctx, loops...)

	startup.Serve(httpkit.Observe(mux, recorder, logger, httpkit.RouteGrouper()))

	serveErr := serving.Wait()

	<-loopsDone

	return serveErr
}
