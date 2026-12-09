package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"github.com/google/uuid"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"tecnocable-go/backend/internal/platform/vodstore"
	"tecnocable-go/backend/internal/trailer"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/redis/go-redis/v9"
	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	adminintro "tecnocable-go/backend/internal/admin/adapters/intro"
	adminmetadata "tecnocable-go/backend/internal/admin/adapters/metadata"
	adminpassword "tecnocable-go/backend/internal/admin/adapters/password"
	adminpostgres "tecnocable-go/backend/internal/admin/adapters/postgres"
	adminsearch "tecnocable-go/backend/internal/admin/adapters/search"
	adminsource "tecnocable-go/backend/internal/admin/adapters/source"
	adminthumbnail "tecnocable-go/backend/internal/admin/adapters/thumbnail"
	adminapplication "tecnocable-go/backend/internal/admin/application"
	admindomain "tecnocable-go/backend/internal/admin/domain"
	advertisinghttp "tecnocable-go/backend/internal/advertising/adapters/http"
	advertisingpostgres "tecnocable-go/backend/internal/advertising/adapters/postgres"
	advertisings3 "tecnocable-go/backend/internal/advertising/adapters/s3"
	advertisingapplication "tecnocable-go/backend/internal/advertising/application"
	addelivery "tecnocable-go/backend/internal/advertising/delivery"
	audiencehttp "tecnocable-go/backend/internal/audience/http"
	audiencepostgres "tecnocable-go/backend/internal/audience/postgres"
	authcustomer "tecnocable-go/backend/internal/auth/adapters/customer"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authpostgres "tecnocable-go/backend/internal/auth/adapters/postgres"
	authredis "tecnocable-go/backend/internal/auth/adapters/redis"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
	authapplication "tecnocable-go/backend/internal/auth/application"
	cataloghttp "tecnocable-go/backend/internal/catalog/adapters/http"
	catalogpostgres "tecnocable-go/backend/internal/catalog/adapters/postgres"
	catalogredis "tecnocable-go/backend/internal/catalog/adapters/redis"
	catalogapplication "tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/platform/config"
	"tecnocable-go/backend/internal/platform/httpapi"
	"tecnocable-go/backend/internal/platform/postgres"
	"tecnocable-go/backend/internal/platform/redisstore"
	"tecnocable-go/backend/internal/platform/s3store"
	playbackhttp "tecnocable-go/backend/internal/playback/adapters/http"
	playbackpostgres "tecnocable-go/backend/internal/playback/adapters/postgres"
	playbackredis "tecnocable-go/backend/internal/playback/adapters/redis"
	"tecnocable-go/backend/internal/playback/adapters/source"
	playbackapplication "tecnocable-go/backend/internal/playback/application"
	profilehttp "tecnocable-go/backend/internal/profile/adapters/http"
	profilenotifier "tecnocable-go/backend/internal/profile/adapters/notifier"
	profilepassword "tecnocable-go/backend/internal/profile/adapters/password"
	profilepostgres "tecnocable-go/backend/internal/profile/adapters/postgres"
	profileredis "tecnocable-go/backend/internal/profile/adapters/redis"
	profileapplication "tecnocable-go/backend/internal/profile/application"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	if err := runStartupMigration(os.Getenv("MIGRATIONS_MODE"), func() error { return postgres.Migrate(cfg.DatabaseURL, cfg.MigrationsDirectory) }); err != nil {
		logger.Error("database migration failed", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	database, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("postgres configuration failed", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	redisClient := redis.NewClient(&redis.Options{Addr: cfg.RedisAddress})
	defer redisClient.Close()
	s3Client, err := minio.New(cfg.S3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: cfg.S3UseTLS,
	})
	if err != nil {
		logger.Error("S3 configuration failed", "error", err)
		os.Exit(1)
	}

	readiness := httpapi.NewCompositeReadiness(
		database,
		redisstore.NewProbe(redisClient),
		s3store.NewProbe(s3Client, cfg.S3Bucket),
	)
	type customerProviderPort interface {
		authapplication.CustomerProvider
		playbackapplication.CustomerProvider
	}
	var customerProvider customerProviderPort
	var registrationHandler *authhttp.RegistrationHandler
	switch cfg.CustomerProvider {
	case config.CustomerProviderSimulated:
		provider := authcustomer.NewLocalProvider(database)
		customerProvider = provider
		registration := authhttp.NewRegistrationHandler()
		registrationHandler = &registration
	case config.CustomerProviderPHP:
		logger.Error("PHP customer provider is required but not implemented yet")
		os.Exit(1)
	case config.CustomerProviderSynced:
		customerProvider = authcustomer.NewSyncedProvider(database)
	default:
		logger.Error("unknown customer provider", "provider", cfg.CustomerProvider)
		os.Exit(1)
	}
	authRepository := authpostgres.NewRepository(database)
	tokenService := authtoken.NewService(
		[]byte(cfg.TokenSigningSecret), cfg.AccessTokenTTL, cfg.RefreshTokenTTL,
		authRepository, time.Now, rand.Reader, customerProvider,
	)
	authService := authapplication.NewService(customerProvider, authRepository, tokenService)
	authHandler := authhttp.NewHandler(authService, time.Now)
	deviceAuthService := authapplication.NewDeviceAuthorizationService(
		authredis.NewDeviceAuthorizationStore(redisClient, time.Now),
		customerProvider,
		authRepository,
		tokenService,
		cfg.DeviceAuthVerificationURL,
		cfg.DeviceAuthTTL,
		cfg.DeviceAuthPollInterval,
		time.Now,
		rand.Reader,
	).WithCustomerLookup(customerProvider)
	deviceAuthHandler := authhttp.NewDeviceHandler(deviceAuthService, time.Now)
	phpSyncHandler := authcustomer.PHPSyncHandler{DB: database, Secret: []byte(os.Getenv("PHP_SYNC_SECRET")), Approver: deviceAuthService}
	authRateLimiter := authredis.NewRateLimiter(redisClient)

	sourceCipher := source.NewCipher(cfg.PlaybackSourceSecret)
	adminRepository := adminpostgres.NewRepository(database, sourceCipher)
	if cfg.AdminBootstrapUsername != "" && cfg.AdminBootstrapPassword != "" {
		passwordHash, err := adminpassword.Hash(cfg.AdminBootstrapPassword)
		if err != nil {
			logger.Error("admin bootstrap password failed", "error", err)
			os.Exit(1)
		}
		if err := adminRepository.EnsureBootstrap(ctx, cfg.AdminBootstrapUsername, passwordHash, cfg.Environment != config.EnvironmentProduction); err != nil {
			logger.Error("admin bootstrap failed", "error", err)
			os.Exit(1)
		}
	}
	metadataHTTPClient := &http.Client{Timeout: 12 * time.Second, Transport: adminmetadata.NewCachedTransport(adminmetadata.PostgresResponseCache{Database: database})}
	metadataSearchStore := adminmetadata.PostgresSearchStore{Database: database}
	var metadataProvider adminapplication.MetadataProvider = adminmetadata.UnavailableProvider{}
	if cfg.TMDbAPIEnabled {
		metadataProvider = adminmetadata.IMDbProvider{Endpoint: cfg.TMDbAPIEndpoint, APIKey: cfg.TMDbAPIKey, ReadAccessToken: cfg.TMDbReadAccessToken, HTTPClient: metadataHTTPClient, SearchStore: metadataSearchStore}
	} else if cfg.IMDbAPIEnabled {
		metadataProvider = adminmetadata.IMDbProvider{Endpoint: cfg.IMDbAPIEndpoint, APIKey: cfg.IMDbAPIKey, ReadAccessToken: cfg.IMDbReadAccessToken, HTTPClient: metadataHTTPClient}
	} else if cfg.Environment != config.EnvironmentProduction {
		metadataProvider = adminmetadata.MockProvider{}
	}
	if cfg.OMDbAPIEnabled {
		omdb := adminmetadata.OMDbProvider{Endpoint: cfg.OMDbAPIEndpoint, APIKey: cfg.OMDbAPIKey, HTTPClient: metadataHTTPClient}
		if cfg.TMDbAPIEnabled || cfg.IMDbAPIEnabled {
			metadataProvider = adminmetadata.FallbackProvider{Primary: metadataProvider, Secondary: omdb}
		} else {
			metadataProvider = omdb
		}
	}
	adminAuthService := adminapplication.NewAuthService(adminRepository, adminpassword.Verifier{}, tokenService)
	validatorAliases := map[string]string{}
	if cfg.Environment != config.EnvironmentProduction {
		validatorAliases["10.0.2.2"] = cfg.DevelopmentPlaybackSourceAlias
		validatorAliases["localhost"] = cfg.DevelopmentPlaybackSourceAlias
		validatorAliases["127.0.0.1"] = cfg.DevelopmentPlaybackSourceAlias
	}
	thumbnailCapture := adminthumbnail.NewCaptureWithTimeout(s3Client, cfg.S3Bucket, cfg.ThumbnailCaptureTimeout)
	previewCapture := adminthumbnail.NewCaptureWithTimeout(s3Client, cfg.S3Bucket, cfg.PreviewCaptureTimeout)
	profileRepository := profilepostgres.NewRepository(database)
	adminContentService := adminapplication.NewService(adminRepository, metadataProvider, adminapplication.SourcePolicy{
		AllowPrivatePlayback: cfg.Environment != config.EnvironmentProduction && cfg.AllowPrivatePlaybackSources,
		AllowedPrivateHosts:  []string{"10.0.2.2"},
	}).WithSourceValidator(adminsource.NewValidator(10*time.Second, validatorAliases)).
		WithVODPreparation(cfg.VODPreparationEnabled).
		WithThumbnailCapture(thumbnailCapture).
		WithPreviewThumbnailCapture(previewCapture).
		WithProfileTemplates(profileRepository)
	adminManagementService := adminapplication.NewManagementService(adminRepository, adminpassword.Hasher{})
	adminHandler := adminhttp.NewHandler(adminAuthService, adminContentService).WithManagement(adminManagementService)
	if cfg.SeedDemoCatalog {
		if err := source.SeedDemoCatalog(ctx, database, sourceCipher); err != nil {
			logger.Error("demo catalog seed failed", "error", err)
			os.Exit(1)
		}
	}
	catalogRepository := catalogpostgres.NewRepository(database)
	catalogEvents := cataloghttp.NewEventBroker()
	catalogBus := catalogredis.NewBus(redisClient, "catalog:changed")
	busCtx, stopBus := context.WithCancel(ctx)
	defer stopBus()
	busReady := make(chan struct{})
	go catalogBus.Run(busCtx, catalogEvents.Notify, busReady)
	select {
	case <-busReady:
	case <-time.After(2 * time.Second):
		logger.Warn("catalog invalidation subscriber is reconnecting")
	}
	notifyCatalog := func() {
		catalogEvents.Notify()
		publishCtx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		if err := catalogBus.Publish(publishCtx); err != nil {
			logger.Warn("catalog invalidation publish failed", "error", err)
		}
	}
	profileService := profileapplication.NewService(
		profileRepository,
		profileRepository,
		profilepassword.NewArgon2IDHasher(),
		profileredis.NewGrantStore(profileredis.NewClient(redisClient), time.Now),
	).WithAdultGrantTTL(cfg.AdultGrantTTL).WithEntryTTL(cfg.RefreshTokenTTL).WithEntryStore(profileredis.NewEntryStore(profileredis.NewClient(redisClient), time.Now, cfg.RefreshTokenTTL))
	profileService = profileService.WithManagement(customerProvider, profileredis.NewManagementStore(profileredis.NewClient(redisClient), time.Now))
	if cfg.Environment != config.EnvironmentProduction && cfg.WhatsAppTestRecipient != "" {
		profileService = profileService.WithAdultPINNotifier(profilenotifier.NewDevNotifier(cfg.WhatsAppTestRecipient), cfg.WhatsAppTestRecipient).WithAdultPINReauth(customerProvider)
	}
	if cfg.WhatsAppEnabled {
		base := strings.TrimSuffix(strings.TrimSpace(os.Getenv("TC_API_BASE")), "/")
		providerURL, parseErr := url.Parse(base)
		allowedHost := strings.TrimSpace(os.Getenv("TC_API_SIGN_HOSTS"))
		if parseErr != nil || allowedHost == "" || !strings.EqualFold(providerURL.Hostname(), allowedHost) {
			logger.Error("WhatsApp PIN signing host invalid")
			os.Exit(1)
		}
		notifier, err := profilenotifier.NewWhatsAppNotifier(
			base+"/enviar_pin_whatsapp.php", os.Getenv("TC_API_TOKEN"), os.Getenv("TC_API_SECRET"), nil,
		)
		if err != nil {
			logger.Error("WhatsApp PIN configuration invalid")
			os.Exit(1)
		}
		profileService = profileService.WithCustomerRefAdultPINNotifier(notifier).WithAdultPINReauth(customerProvider)
	}
	profileHandler := profilehttp.NewHandler(profileService, profileService)
	catalogAccess := catalogapplication.NewAccessPolicy(profileRepository, profileService)
	catalogService := catalogapplication.NewService(catalogRepository)
	catalogHandler := cataloghttp.NewHandler(catalogService, catalogAccess)
	movieCatalogService := catalogapplication.NewMovieService(catalogRepository)
	movieCatalogHandler := cataloghttp.NewMovieHandler(movieCatalogService, catalogAccess)
	seriesCatalogHandler := cataloghttp.NewSeriesHandler(catalogapplication.NewSeriesService(catalogRepository), catalogAccess)
	advertisingRepository := advertisingpostgres.NewRepository(database)
	advertisingHandler := advertisinghttp.NewHandler(
		advertisingapplication.NewService(advertisingRepository),
		advertisingapplication.NewAdminService(advertisingRepository),
		advertisings3.New(s3Client, cfg.S3Bucket),
	).WithDemoEnabled(cfg.AdvertisingDemoEnabled)
	adminSearchHandler := adminsearch.NewHandler(adminsearch.NewPostgres(database), cfg.AdvertisingDemoEnabled)
	playbackRepository := playbackpostgres.NewRepository(database)
	audienceRepository := audiencepostgres.NewRepository(database)
	adDeliveryStore := addelivery.NewStore(database)
	adDeliveryHandler := addelivery.Handler{Store: adDeliveryStore}
	trailerStore := trailer.EventStore{DB: database}
	trailerHandler := cataloghttp.NewTrailerEventHandler(movieCatalogService, catalogapplication.NewSeriesService(catalogRepository), catalogAccess, trailerStore)
	youtubeTrailersEnabled := os.Getenv("YOUTUBE_TRAILERS_ENABLED") == "true"
	audienceHandler := audiencehttp.NewHandler(audienceRepository)
	audienceAdminHandler := audiencehttp.NewAdminHandler(database)
	snapshotContext, stopSnapshots := context.WithCancel(ctx)
	defer stopSnapshots()
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			work, cancel := context.WithTimeout(snapshotContext, 15*time.Second)
			if err := adDeliveryStore.Sweep(work); err != nil {
				logger.Warn("advertising reconciliation failed", "error", err)
			}
			cancel()
			select {
			case <-snapshotContext.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			pruneContext, cancelPrune := context.WithTimeout(snapshotContext, 15*time.Second)
			if err := trailerStore.Prune(pruneContext); err != nil {
				logger.Warn("trailer retention failed", "error", err)
			}
			cancelPrune()
			sampleContext, cancelSample := context.WithTimeout(snapshotContext, 45*time.Second)
			if err := audienceRepository.Snapshot(sampleContext, time.Now()); err != nil {
				logger.Warn("audience snapshot failed", "error", err)
			}
			cancelSample()
			select {
			case <-snapshotContext.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	leaseManager := playbackredis.NewLeaseManager(redisClient, time.Now)
	playbackService := playbackapplication.NewService(
		customerProvider, playbackRepository, playbackRepository,
		source.NewFixedURLResolver(database, sourceCipher, source.URLPolicy{
			AllowHTTPHosts: func() []string {
				if cfg.Environment != config.EnvironmentProduction && cfg.AllowPrivatePlaybackSources {
					return []string{"10.0.2.2"}
				}
				return nil
			}(),
			AllowPrivateHTTP:        cfg.Environment != config.EnvironmentProduction && cfg.AllowPrivatePlaybackSources,
			LocalMediaPublicBaseURL: cfg.LocalMediaPublicBaseURL,
		}), profileService, leaseManager,
		cfg.PlaybackHeartbeatInterval, cfg.PlaybackLeaseTTL, time.Now,
	).WithProfileBindings(leaseManager).WithPolicyBindings(leaseManager).WithAudience(audienceRepository)
	vodSecret := sha256.Sum256([]byte("tecnocable-vod-ticket:" + cfg.TokenSigningSecret))
	vodSigner := vodstore.NewSigner(cfg.VODPublicBaseURL, vodSecret[:], time.Now)
	privateVODStore := vodstore.MinioStore{Client: s3Client, Bucket: cfg.S3Bucket}
	if cfg.VODPreparationEnabled {
		if err := privateVODStore.RequirePrivate(ctx); err != nil {
			logger.Error("VOD storage is not private", "code", err.Error())
			os.Exit(1)
		}
	}
	playbackService = playbackService.WithMediaURLs(vodSigner).WithMediaAuthorizations(leaseManager)
	vodHandler := vodstore.NewHandler(vodSigner, privateVODStore, func(ctx context.Context, c vodstore.Claims) error {
		return playbackService.AuthorizeVOD(ctx, c.Customer, c.Profile, c.Playback)
	})
	playbackHandler := playbackhttp.NewHandler(playbackService)

	progressService := playbackapplication.NewProgressService(playbackRepository, time.Now).WithAdultGrantChecker(profileService)
	progressHandler := playbackhttp.NewProgressHandler(progressService)
	registerAuth := func(mux *http.ServeMux) {
		mux.Handle("POST /v1/integrations/php/customer-service", phpSyncHandler)
		mux.HandleFunc("POST /v1/integrations/php/customer-batch", phpSyncHandler.Batch)
		mux.HandleFunc("POST /v1/integrations/php/device-approvals", phpSyncHandler.ApproveDevice)
		mux.Handle("POST /v1/integrations/php/go-account-deactivations", authhttp.RateLimit(authRateLimiter, "go-account-deactivation", 10, 10*time.Minute, http.HandlerFunc(phpSyncHandler.DeactivateGOAccount)))
		if registrationHandler != nil {
			mux.HandleFunc("GET /v1/auth/registration", registrationHandler.Availability)
			mux.Handle("POST /v1/auth/register", authhttp.RateLimit(authRateLimiter, "register", 5, time.Hour, http.HandlerFunc(registrationHandler.Register)))
		}
		mux.Handle("POST /v1/auth/refresh", authhttp.RateLimit(authRateLimiter, "refresh", 12000, time.Minute, authhttp.NewRefreshHandler(authService, time.Now)))
		mux.Handle("POST /v1/auth/login", authhttp.RateLimitLogin(authRateLimiter, "login", 10, 10*time.Minute, http.HandlerFunc(authHandler.Login)))
		if cfg.DeviceAuthEnabled {
			mux.Handle("POST /v1/auth/device/authorizations", authhttp.RateLimit(authRateLimiter, "device-begin", 10000, time.Minute, http.HandlerFunc(deviceAuthHandler.Begin)))
			mux.Handle("POST /v1/auth/device/authorizations/{user_code}/approve", authhttp.RateLimit(authRateLimiter, "device-approve", 10, 10*time.Minute, http.HandlerFunc(deviceAuthHandler.Approve)))
			// Polling uses opaque high-entropy codes; keep an abuse ceiling without penalizing households behind CGNAT.
			mux.Handle("POST /v1/auth/device/token", authhttp.RateLimit(authRateLimiter, "device-poll", 1200, time.Minute, http.HandlerFunc(deviceAuthHandler.Exchange)))
		}
		mux.Handle("POST /v1/admin/auth/login", authhttp.RateLimitLogin(authRateLimiter, "admin-login", 10, 10*time.Minute, http.HandlerFunc(adminHandler.Login)))
		mux.HandleFunc("POST /v1/admin/auth/refresh", adminHandler.RefreshSession)
		mux.HandleFunc("POST /v1/admin/auth/logout", adminHandler.Logout)
		protected := authhttp.RequireAccessToken(tokenService)
		mux.Handle("GET /v1/me", protected(authhttp.NewMeHandler(customerProvider)))
		profileProtected := func(source profilehttp.ProfileIDSource, handler http.Handler) http.Handler {
			return protected(profilehttp.RequireEntry(profileService, source, cataloghttp.TrailerYouTubeEnabled(youtubeTrailersEnabled, handler)))
		}
		playbackProfile := func(request *http.Request) (string, error) {
			if _, err := uuid.Parse(request.PathValue("playback_id")); err != nil {
				return "", err
			}
			return leaseManager.ProfileFor(request.Context(), authhttp.CustomerRef(request.Context()), request.PathValue("playback_id"))
		}
		adminProtected := adminhttp.RequireAdmin(tokenService, adminRepository)
		mux.Handle("GET /v1/admin/customers", adminProtected(listCustomerAccounts(database)))
		mux.Handle("GET /v1/admin/search/{kind}", adminProtected(http.HandlerFunc(adminSearchHandler.Search)))
		mux.Handle("GET /v1/admin/catalog-summary", adminProtected(http.HandlerFunc(adminSearchHandler.CatalogSummary)))
		adminMutation := func(handler http.Handler) http.Handler {
			return adminProtected(cataloghttp.NotifyOnSuccess(handler, notifyCatalog))
		}
		mux.Handle("GET /v1/admin/audience/live", adminProtected(http.HandlerFunc(audienceAdminHandler.Live)))
		mux.Handle("GET /v1/admin/ads/delivery-policy", adminProtected(http.HandlerFunc(adDeliveryHandler.Policy)))
		mux.Handle("GET /v1/admin/ads/capabilities", adminProtected(http.HandlerFunc(adDeliveryHandler.Capabilities)))
		mux.Handle("PUT /v1/admin/ads/delivery-policy", adminProtected(http.HandlerFunc(adDeliveryHandler.Policy)))
		mux.Handle("POST /v1/admin/ads/orders/check", adminProtected(http.HandlerFunc(adDeliveryHandler.CheckOrder)))
		mux.Handle("POST /v1/admin/ads/simulate", adminProtected(http.HandlerFunc(adDeliveryHandler.Simulate)))
		mux.Handle("POST /v1/admin/ads/schedule/compile", adminProtected(http.HandlerFunc(adDeliveryHandler.CompileSchedule)))
		mux.Handle("GET /v1/admin/ads/orders", adminProtected(http.HandlerFunc(adDeliveryHandler.Orders)))
		mux.Handle("POST /v1/admin/ads/orders", adminProtected(http.HandlerFunc(adDeliveryHandler.Orders)))
		mux.Handle("PATCH /v1/admin/ads/orders/{order_id}", adminProtected(http.HandlerFunc(adDeliveryHandler.Orders)))
		mux.Handle("PUT /v1/admin/ads/orders/{order_id}/schedule", adminProtected(http.HandlerFunc(adDeliveryHandler.ReprogramOrder)))
		mux.Handle("POST /v1/admin/ads/orders/{order_id}/schedule/preview", adminProtected(http.HandlerFunc(adDeliveryHandler.PreviewSchedule)))
		mux.Handle("POST /v1/admin/ads/orders/{order_id}/withdraw", adminProtected(http.HandlerFunc(adDeliveryHandler.WithdrawOrder)))
		mux.Handle("GET /v1/admin/ads/orders/{order_id}/withdraw-preview", adminProtected(http.HandlerFunc(adDeliveryHandler.WithdrawPreview)))
		mux.Handle("GET /v1/admin/ads/orders/{order_id}/diagnostics", adminProtected(http.HandlerFunc(adDeliveryHandler.Diagnostics)))
		mux.Handle("GET /v1/admin/ads/orders/{order_id}/schedule/history", adminProtected(http.HandlerFunc(adDeliveryHandler.ScheduleHistory)))
		mux.Handle("GET /v1/admin/ads/inventory", adminProtected(http.HandlerFunc(adDeliveryHandler.Inventory)))
		mux.Handle("PUT /v1/admin/ads/inventory/capacity", adminProtected(http.HandlerFunc(adDeliveryHandler.HourCapacity)))
		mux.Handle("POST /v1/admin/ads/bookings", adminProtected(http.HandlerFunc(adDeliveryHandler.Bookings)))
		mux.Handle("DELETE /v1/admin/ads/bookings", adminProtected(http.HandlerFunc(adDeliveryHandler.Bookings)))
		mux.Handle("GET /v1/admin/ads/analytics", adminProtected(http.HandlerFunc(adDeliveryHandler.Analytics)))
		mux.Handle("GET /v1/admin/ads/overview", adminProtected(http.HandlerFunc(adDeliveryHandler.Overview)))
		mux.Handle("GET /v1/admin/ads/advertisers", adminProtected(http.HandlerFunc(adDeliveryHandler.Advertisers)))
		mux.Handle("GET /v1/admin/ads/business-settings", adminProtected(http.HandlerFunc(adDeliveryHandler.BusinessSettings)))
		mux.Handle("PUT /v1/admin/ads/business-settings", adminProtected(http.HandlerFunc(adDeliveryHandler.BusinessSettings)))
		mux.Handle("GET /v1/admin/ads/uncertain", adminProtected(http.HandlerFunc(adDeliveryHandler.Uncertain)))
		mux.Handle("POST /v1/admin/ads/uncertain/{opportunity_id}/release", adminProtected(http.HandlerFunc(adDeliveryHandler.Uncertain)))
		mux.Handle("POST /v1/ads/opportunities", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(adDeliveryHandler.Select)))
		mux.Handle("POST /v1/ads/opportunities/{opportunity_id}/{action}", protected(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Durable evidence/closure of an already owned opportunity survives entry
			// expiry. Starting a presentation still requires current profile permission.
			if r.PathValue("action") == "confirm" || r.PathValue("action") == "finish" {
				adDeliveryHandler.Opportunity(w, r)
				return
			}
			profilehttp.RequireEntry(profileService, profilehttp.HeaderProfileID, http.HandlerFunc(adDeliveryHandler.Opportunity)).ServeHTTP(w, r)
		})))
		mux.Handle("GET /v1/admin/audience/timeseries", adminProtected(http.HandlerFunc(audienceAdminHandler.Timeseries)))
		mux.Handle("GET /v1/admin/audience/sections", adminProtected(http.HandlerFunc(audienceAdminHandler.Sections)))
		mux.Handle("GET /v1/admin/audience/contents", adminProtected(http.HandlerFunc(audienceAdminHandler.Contents)))
		mux.Handle("GET /v1/admin/audience/insights", adminProtected(http.HandlerFunc(audienceAdminHandler.Insights)))
		mux.Handle("GET /v1/admin/audience/export.csv", adminProtected(http.HandlerFunc(audienceAdminHandler.CSV)))
		mux.Handle("GET /v1/admin/profile-templates", adminProtected(http.HandlerFunc(adminHandler.ListProfileTemplates)))
		mux.Handle("POST /v1/admin/profile-templates", adminMutation(http.HandlerFunc(adminHandler.CreateProfileTemplate)))
		mux.Handle("PATCH /v1/admin/profile-templates/{template_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateProfileTemplate)))
		mux.Handle("GET /v1/admin/rating-policy", adminProtected(http.HandlerFunc(adminHandler.GetRatingPolicy)))
		mux.Handle("PUT /v1/admin/rating-policy", adminMutation(http.HandlerFunc(adminHandler.UpdateRatingPolicy)))
		mux.Handle("GET /v1/admin/metadata/movies", adminProtected(http.HandlerFunc(adminHandler.SearchMetadata)))
		mux.Handle("GET /v1/admin/metadata/movies/{provider_id}", adminProtected(http.HandlerFunc(adminHandler.GetMovieMetadata)))
		mux.Handle("GET /v1/admin/metadata/series", adminProtected(http.HandlerFunc(adminHandler.SearchSeriesMetadata)))
		mux.Handle("GET /v1/admin/metadata/series/{provider_id}", adminProtected(http.HandlerFunc(adminHandler.GetSeriesMetadata)))
		mux.Handle("GET /v1/admin/movies", adminProtected(http.HandlerFunc(adminHandler.ListMovies)))
		mux.Handle("POST /v1/admin/movies", adminMutation(http.HandlerFunc(adminHandler.CreateMovie)))
		mux.Handle("PATCH /v1/admin/movies/{movie_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateMovie)))
		mux.Handle("DELETE /v1/admin/movies/{movie_id}/permanent", adminMutation(http.HandlerFunc(adminHandler.DeleteMovie)))
		mux.Handle("GET /v1/admin/categories", adminProtected(http.HandlerFunc(adminHandler.ListCategories)))
		mux.Handle("POST /v1/admin/categories", adminMutation(http.HandlerFunc(adminHandler.CreateCategory)))
		mux.Handle("PATCH /v1/admin/categories/{category_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateCategory)))
		mux.Handle("GET /v1/admin/channels", adminProtected(http.HandlerFunc(adminHandler.ListChannels)))
		mux.Handle("POST /v1/admin/channels", adminMutation(http.HandlerFunc(adminHandler.CreateChannel)))
		mux.Handle("PATCH /v1/admin/channels/{channel_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateChannel)))
		mux.Handle("DELETE /v1/admin/channels/{channel_id}", adminMutation(http.HandlerFunc(adminHandler.ArchiveChannel)))
		mux.Handle("DELETE /v1/admin/channels/{channel_id}/permanent", adminMutation(http.HandlerFunc(adminHandler.DeleteChannel)))
		mux.Handle("GET /v1/admin/series", adminProtected(http.HandlerFunc(adminHandler.ListSeries)))
		mux.Handle("POST /v1/admin/series", adminMutation(http.HandlerFunc(adminHandler.CreateSeries)))
		mux.Handle("PATCH /v1/admin/series/{series_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateSeries)))
		mux.Handle("GET /v1/admin/series/{series_id}/seasons", adminProtected(http.HandlerFunc(adminHandler.ListSeasons)))
		mux.Handle("POST /v1/admin/series/{series_id}/seasons", adminMutation(http.HandlerFunc(adminHandler.CreateSeason)))
		mux.Handle("PATCH /v1/admin/seasons/{season_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateSeason)))
		mux.Handle("POST /v1/admin/seasons/{season_id}/detect-intros", adminMutation(http.HandlerFunc(adminHandler.QueueSeasonIntroDetection)))
		mux.Handle("GET /v1/admin/seasons/{season_id}/intro-detection", adminProtected(http.HandlerFunc(adminHandler.GetIntroDetectionProgress)))
		mux.Handle("GET /v1/admin/seasons/{season_id}/intro-detection/events", adminProtected(http.HandlerFunc(adminHandler.StreamIntroDetectionProgress)))
		mux.Handle("GET /v1/admin/seasons/{season_id}/episodes", adminProtected(http.HandlerFunc(adminHandler.ListEpisodes)))
		mux.Handle("POST /v1/admin/seasons/{season_id}/episodes", adminMutation(http.HandlerFunc(adminHandler.CreateEpisode)))
		mux.Handle("PATCH /v1/admin/episodes/{episode_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateEpisode)))
		mux.Handle("POST /v1/admin/{entity_type}/{entity_id}/validate-source", adminMutation(http.HandlerFunc(adminHandler.ValidateSource)))
		mux.Handle("POST /v1/admin/{entity_type}/{entity_id}/recapture-thumbnail", adminMutation(http.HandlerFunc(adminHandler.RecaptureThumbnail)))
		mux.Handle("GET /v1/admin/movies/{entity_id}/processing", adminProtected(http.HandlerFunc(adminHandler.ListMediaProcessing)))
		mux.Handle("POST /v1/admin/movies/{entity_id}/processing/retry", adminMutation(http.HandlerFunc(adminHandler.RetryMediaProcessing)))
		mux.Handle("GET /v1/admin/episodes/{entity_id}/processing", adminProtected(http.HandlerFunc(adminHandler.ListMediaProcessing)))
		mux.Handle("POST /v1/admin/episodes/{entity_id}/processing/retry", adminMutation(http.HandlerFunc(adminHandler.RetryMediaProcessing)))
		mux.Handle("GET /v1/admin/movies/{entity_id}/marker-analysis", adminProtected(http.HandlerFunc(adminHandler.GetMarkerAnalysisProgress)))
		mux.Handle("GET /v1/admin/movies/{entity_id}/marker-analysis/events", adminProtected(http.HandlerFunc(adminHandler.StreamMarkerAnalysisProgress)))
		mux.Handle("GET /v1/admin/movies/{entity_id}/marker-certifications", adminProtected(http.HandlerFunc(adminHandler.ListMarkerCertifications)))
		mux.Handle("POST /v1/admin/movies/{entity_id}/marker-certifications/review", adminMutation(http.HandlerFunc(adminHandler.ReviewMarkerCertification)))
		mux.Handle("GET /v1/admin/episodes/{entity_id}/marker-analysis", adminProtected(http.HandlerFunc(adminHandler.GetMarkerAnalysisProgress)))
		mux.Handle("GET /v1/admin/episodes/{entity_id}/marker-analysis/events", adminProtected(http.HandlerFunc(adminHandler.StreamMarkerAnalysisProgress)))
		mux.Handle("GET /v1/admin/episodes/{entity_id}/marker-certifications", adminProtected(http.HandlerFunc(adminHandler.ListMarkerCertifications)))
		mux.Handle("POST /v1/admin/episodes/{entity_id}/marker-certifications/review", adminMutation(http.HandlerFunc(adminHandler.ReviewMarkerCertification)))
		mux.Handle("POST /v1/admin/{entity_type}/{entity_id}/preview", adminProtected(http.HandlerFunc(adminHandler.PreviewSource)))
		mux.Handle("DELETE /v1/admin/{entity_type}/{entity_id}", adminMutation(http.HandlerFunc(adminHandler.ArchiveContent)))
		mux.Handle("DELETE /v1/admin/{entity_type}/{entity_id}/permanent", adminMutation(http.HandlerFunc(adminHandler.DeleteContent)))
		mux.Handle("GET /v1/admin/administrators", adminProtected(http.HandlerFunc(adminHandler.ListAdmins)))
		mux.Handle("POST /v1/admin/administrators", adminProtected(http.HandlerFunc(adminHandler.CreateAdmin)))
		mux.Handle("PATCH /v1/admin/administrators/{admin_id}", adminProtected(http.HandlerFunc(adminHandler.UpdateAdmin)))
		mux.Handle("GET /v1/admin/ads", adminProtected(http.HandlerFunc(advertisingHandler.List)))
		mux.Handle("POST /v1/admin/ads", adminMutation(http.HandlerFunc(advertisingHandler.Create)))
		mux.Handle("PATCH /v1/admin/ads/{ad_id}", adminMutation(http.HandlerFunc(advertisingHandler.Update)))
		mux.Handle("DELETE /v1/admin/ads/{ad_id}", adminMutation(http.HandlerFunc(advertisingHandler.Archive)))
		mux.Handle("DELETE /v1/admin/ads/{ad_id}/permanent", adminMutation(http.HandlerFunc(advertisingHandler.Delete)))
		mux.Handle("POST /v1/admin/ad-assets", adminMutation(http.HandlerFunc(advertisingHandler.Upload)))
		mux.Handle("POST /v1/admin/poster-assets", adminMutation(http.HandlerFunc(advertisingHandler.UploadPoster)))
		mux.Handle("POST /v1/admin/ads/demo", adminMutation(http.HandlerFunc(advertisingHandler.CreateDemo)))
		mux.Handle("GET /v1/ads/active", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(advertisingHandler.Active)))
		mux.Handle("GET /v1/channels", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(catalogHandler.List)))
		mux.HandleFunc("GET /v1/assets/tmdb/{size}/{file}", cataloghttp.TMDBArtwork)
		mux.Handle("GET /v1/categories", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(catalogHandler.ListCategories)))
		mux.Handle("GET /v1/channels/{channel_id}", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(catalogHandler.Get)))
		mux.Handle("GET /v1/movies", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(movieCatalogHandler.List)))
		mux.Handle("GET /v1/movies/top", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(movieCatalogHandler.Top)))
		mux.Handle("GET /v1/movies/{movie_id}", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(movieCatalogHandler.Get)))
		mux.Handle("GET /v1/series", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(seriesCatalogHandler.List)))
		mux.Handle("GET /v1/series/{series_id}/similar", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(seriesCatalogHandler.Similar)))
		mux.Handle("GET /v1/series/{series_id}", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(seriesCatalogHandler.Get)))
		mux.Handle("GET /v1/episodes/{episode_id}", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(seriesCatalogHandler.GetEpisode)))
		mux.Handle("GET /v1/episodes/{episode_id}/next", profileProtected(profilehttp.HeaderProfileID, http.HandlerFunc(seriesCatalogHandler.GetNextEpisode)))
		mux.Handle("GET /v1/catalog/events", protected(catalogEvents))
		mux.Handle("GET /v1/profiles", protected(http.HandlerFunc(profileHandler.List)))
		mux.Handle("POST /v1/profiles", protected(http.HandlerFunc(profileHandler.Create)))
		mux.Handle("POST /v1/profiles/management-grants", protected(authhttp.RateLimit(authRateLimiter, "profile-management", 5, 15*time.Minute, http.HandlerFunc(profileHandler.ManagementGrant))))
		mux.Handle("DELETE /v1/profiles/management-grants", protected(http.HandlerFunc(profileHandler.RevokeManagementGrant)))
		mux.Handle("PATCH /v1/profiles/{profile_id}", protected(http.HandlerFunc(profileHandler.Update)))
		mux.Handle("PUT /v1/profiles/{profile_id}/pin", protected(authhttp.RateLimitProfile(authRateLimiter, "profile-pin", 5, 15*time.Minute, http.HandlerFunc(profileHandler.SetProfilePIN))))
		mux.Handle("DELETE /v1/profiles/{profile_id}/pin", protected(authhttp.RateLimitProfile(authRateLimiter, "profile-pin", 5, 15*time.Minute, http.HandlerFunc(profileHandler.DeleteProfilePIN))))
		mux.Handle("POST /v1/profiles/{profile_id}/unlock", protected(authhttp.RateLimitProfile(authRateLimiter, "profile-pin", 5, 15*time.Minute, http.HandlerFunc(profileHandler.VerifyProfilePIN))))
		mux.Handle("DELETE /v1/profiles/{profile_id}/unlock", protected(http.HandlerFunc(profileHandler.RevokeProfileUnlock)))
		mux.Handle("GET /v1/parental/settings", protected(http.HandlerFunc(profileHandler.GetSettings)))
		mux.Handle("PUT /v1/parental/settings", protected(http.HandlerFunc(profileHandler.UpdateSettings)))
		mux.Handle("GET /v1/profile-templates", protected(http.HandlerFunc(profileHandler.ListTemplates)))
		mux.Handle("PUT /v1/parental/pin", profileProtected(profilehttp.HeaderProfileID, authhttp.RateLimitSelectedProfile(authRateLimiter, "parental-pin", 5, 15*time.Minute, http.HandlerFunc(profileHandler.SetPIN))))
		mux.Handle("POST /v1/parental/pin/generate", profileProtected(profilehttp.HeaderProfileID, authhttp.RateLimitSelectedProfile(authRateLimiter, "parental-pin-generate", 3, 15*time.Minute, http.HandlerFunc(profileHandler.GenerateAdultPIN))))
		mux.Handle("POST /v1/parental/grants", profileProtected(profilehttp.BodyProfileID, authhttp.RateLimitSelectedProfile(authRateLimiter, "parental-grant", 5, 15*time.Minute, http.HandlerFunc(profileHandler.CreateGrant))))
		mux.Handle("DELETE /v1/parental/grants/{profile_id}", profileProtected(profilehttp.PathProfileID, http.HandlerFunc(profileHandler.RevokeAdultGrant)))
		mux.Handle("POST /v1/playbacks", profileProtected(profilehttp.BodyProfileID, http.HandlerFunc(playbackHandler.Create)))
		mux.Handle("POST /v1/trailers/events", profileProtected(profilehttp.HeaderProfileID, authhttp.RateLimitSelectedProfile(authRateLimiter, "trailer-events", 120, time.Minute, http.HandlerFunc(trailerHandler.Event))))
		mux.Handle("POST /v1/audience/events", profileProtected(profilehttp.BodyProfileID, http.HandlerFunc(audienceHandler.Event)))
		mux.Handle("PUT /v1/playbacks/{playback_id}/heartbeat", profileProtected(playbackProfile, http.HandlerFunc(playbackHandler.Heartbeat)))
		// Cancellation only revokes an owned lease; it remains possible after entry proof expiry.
		mux.Handle("DELETE /v1/playbacks/{playback_id}", protected(http.HandlerFunc(playbackHandler.Release)))
		mux.Handle("GET /v1/progress/{profile_id}/{content_type}/{content_id}", profileProtected(profilehttp.PathProfileID, http.HandlerFunc(progressHandler.Get)))
		mux.Handle("POST /v1/progress", profileProtected(profilehttp.BodyProfileID, http.HandlerFunc(progressHandler.Save)))
		mux.Handle("GET /v1/progress/{profile_id}", profileProtected(profilehttp.PathProfileID, http.HandlerFunc(progressHandler.List)))
		mux.Handle("GET /v1/vod/file", vodHandler)
		mux.Handle("GET /assets/{key...}", s3store.NewAssetHandler(s3Client, cfg.S3Bucket, catalogRepository))
	}
	metrics := httpapi.NewMetrics()
	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           httpapi.TVClientCORS(httpapi.NewRouterWithMetrics(readiness, metrics, registerAuth), strings.Split(os.Getenv("WEBOS_ALLOWED_ORIGINS")+","+os.Getenv("TV_ALLOWED_ORIGINS"), ",")),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownSignal, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	var metricsServer *http.Server
	if address := strings.TrimSpace(os.Getenv("METRICS_ADDR")); address != "" {
		metricsMux := http.NewServeMux()
		metricsMux.HandleFunc("GET /metrics", func(response http.ResponseWriter, request *http.Request) {
			metrics.ServeHTTP(response, request)
			var memory runtime.MemStats
			runtime.ReadMemStats(&memory)
			_, _ = fmt.Fprintf(response, "tcgo_go_heap_alloc_bytes %d\ntcgo_go_heap_inuse_bytes %d\ntcgo_go_memory_sys_bytes %d\ntcgo_go_goroutines %d\ntcgo_go_gc_cycles_total %d\n", memory.HeapAlloc, memory.HeapInuse, memory.Sys, runtime.NumGoroutine(), memory.NumGC)
			stats := database.Stat()
			_, _ = fmt.Fprintf(response, "tcgo_postgres_pool_acquired %d\ntcgo_postgres_pool_idle %d\ntcgo_postgres_pool_total %d\ntcgo_postgres_pool_max %d\ntcgo_postgres_pool_empty_acquire_total %d\ntcgo_postgres_pool_empty_acquire_wait_seconds_total %g\n",
				stats.AcquiredConns(), stats.IdleConns(), stats.TotalConns(), stats.MaxConns(), stats.EmptyAcquireCount(), stats.EmptyAcquireWaitTime().Seconds())
		})
		metricsServer = &http.Server{Addr: address, Handler: metricsMux, ReadHeaderTimeout: 5 * time.Second}
		go func() {
			if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logger.Error("metrics server failed", "error", err)
			}
		}()
	}
	if cfg.VODPreparationEnabled {
		preparer := adminsource.NewVODPreparer(adminsource.VODLimits{MaxBytes: cfg.VODMaxBytes, Timeout: cfg.VODTimeout, MaxDuration: cfg.VODMaxDuration, Concurrency: cfg.VODConcurrency}, cfg.Environment != config.EnvironmentProduction && cfg.AllowPrivatePlaybackSources, validatorAliases)
		worker := adminapplication.NewVODWorker(adminRepository, preparer, privateVODStore, cfg.VODTimeout)
		for i := 0; i < cfg.VODConcurrency; i++ {
			go func() {
				ticker := time.NewTicker(2 * time.Second)
				defer ticker.Stop()
				for {
					if err := worker.RunOne(shutdownSignal); err != nil {
						logger.Error("VOD worker failed", "code", "VOD_WORKER_FAILED")
					}
					select {
					case <-shutdownSignal.Done():
						return
					case <-ticker.C:
					}
				}
			}()
		}
	}
	if cfg.MediaProcessingWorkerEnabled {
		worker := adminapplication.NewMediaProcessingWorker(adminRepository, previewCapture)
		go func() {
			ticker := time.NewTicker(cfg.MediaProcessingWorkerTick)
			defer ticker.Stop()
			for {
				select {
				case <-shutdownSignal.Done():
					return
				case <-ticker.C:
					result, err := worker.RunBatch(shutdownSignal, cfg.MediaProcessingBatchSize)
					if err != nil {
						logger.Error("media processing worker failed", "error", err)
					} else if result.Attempted > 0 {
						logger.Info("media processing batch", "attempted", result.Attempted, "completed", result.Completed, "failed", result.Failed)
						if result.Completed > 0 {
							notifyCatalog()
						}
					}
				}
			}
		}()
	}
	if cfg.ThumbnailWorkerEnabled {
		worker := adminapplication.NewThumbnailWorker(adminRepository, thumbnailCapture, adminapplication.ThumbnailWorkerOptions{
			BatchSize: cfg.ThumbnailBatchSize, Concurrency: cfg.ThumbnailConcurrency, FailureThreshold: cfg.ThumbnailFailureThreshold,
			RetryDelay: cfg.ThumbnailRetryDelay, FailureBackoff: cfg.ThumbnailFailureBackoff, GlobalPause: cfg.ThumbnailGlobalPause,
		})
		go func() {
			ticker := time.NewTicker(cfg.ThumbnailWorkerTick)
			defer ticker.Stop()
			for {
				select {
				case <-shutdownSignal.Done():
					return
				case <-ticker.C:
					result, err := worker.RunBatch(shutdownSignal)
					if err != nil {
						logger.Error("thumbnail worker failed", "error", err)
					} else if result.Attempted > 0 || result.Paused {
						logger.Info("thumbnail worker batch", "attempted", result.Attempted, "succeeded", result.Succeeded, "failed", result.Failed, "paused", result.Paused)
					}
				}
			}
		}()
	}
	if cfg.IntroDetectionWorkerEnabled {
		worker := adminapplication.NewIntroDetectionWorkerWithVisualVerifier(
			adminRepository,
			adminintro.ChromaprintExtractor{Timeout: cfg.IntroDetectionTimeout, AnalysisLimitSeconds: cfg.IntroDetectionAnalysisSeconds, HostAliases: validatorAliases},
			adminintro.FrameVerifier{Timeout: cfg.IntroDetectionTimeout, HostAliases: validatorAliases},
			adminapplication.IntroDetectionWorkerOptions{
				MinimumDurationSeconds: cfg.IntroDetectionMinimumSeconds,
				MaximumDurationSeconds: cfg.IntroDetectionMaximumSeconds,
				SearchWindowSeconds:    cfg.IntroDetectionAnalysisSeconds,
				MinimumEpisodeCoverage: float64(cfg.IntroDetectionCoveragePercent) / 100,
				MaximumBitDifference:   cfg.IntroDetectionMaximumBitDifference,
				AutoApplyConfidence:    float64(cfg.IntroDetectionConfidencePercent) / 100,
				AutoApplyEnabled:       cfg.IntroV3AutoApplyEnabled,
				AnalysisProfile: admindomain.AnalysisProfile{
					ScanStrideSeconds:   int64(cfg.IntroScanStrideSeconds),
					DenseOpeningSeconds: int64(cfg.IntroDenseOpeningSeconds),
					DenseEndingSeconds:  int64(cfg.IntroDenseEndingSeconds),
					SampleSeconds:       int64(cfg.IntroSampleSeconds),
					MaximumWindows:      cfg.IntroMaximumWindowsPerEpisode,
				},
			},
		)
		go func() {
			ticker := time.NewTicker(cfg.IntroDetectionWorkerTick)
			defer ticker.Stop()
			for {
				select {
				case <-shutdownSignal.Done():
					return
				case <-ticker.C:
					result, err := worker.RunOnce(shutdownSignal)
					if err != nil {
						logger.Error("intro detection worker failed", "season_id", result.SeasonID, "error", err)
					} else if result.Processed {
						logger.Info("intro detection completed", "season_id", result.SeasonID, "episodes", result.Episodes, "detections", result.Detections)
					}
				}
			}
		}()
	}
	go func() {
		logger.Info("API listening", "address", cfg.HTTPAddress, "environment", cfg.Environment)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("API server failed", "error", err)
			stop()
		}
	}()

	<-shutdownSignal.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("API shutdown failed", "error", err)
	}
	if metricsServer != nil {
		if err := metricsServer.Shutdown(shutdownCtx); err != nil {
			logger.Error("metrics shutdown failed", "error", err)
		}
	}
}
