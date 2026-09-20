package main

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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
	adminsource "tecnocable-go/backend/internal/admin/adapters/source"
	adminthumbnail "tecnocable-go/backend/internal/admin/adapters/thumbnail"
	adminapplication "tecnocable-go/backend/internal/admin/application"
	admindomain "tecnocable-go/backend/internal/admin/domain"
	authcustomer "tecnocable-go/backend/internal/auth/adapters/customer"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authpostgres "tecnocable-go/backend/internal/auth/adapters/postgres"
	authredis "tecnocable-go/backend/internal/auth/adapters/redis"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
	authapplication "tecnocable-go/backend/internal/auth/application"
	cataloghttp "tecnocable-go/backend/internal/catalog/adapters/http"
	catalogpostgres "tecnocable-go/backend/internal/catalog/adapters/postgres"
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
	if err := postgres.Migrate(cfg.DatabaseURL, cfg.MigrationsDirectory); err != nil {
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
	switch cfg.CustomerProvider {
	case config.CustomerProviderSimulated:
		customerProvider = authcustomer.NewSimulatedProvider()
	case config.CustomerProviderPHP:
		logger.Error("PHP customer provider is required but not implemented yet")
		os.Exit(1)
	default:
		logger.Error("unknown customer provider", "provider", cfg.CustomerProvider)
		os.Exit(1)
	}
	authRepository := authpostgres.NewRepository(database)
	tokenService := authtoken.NewService(
		[]byte(cfg.TokenSigningSecret), cfg.AccessTokenTTL, cfg.RefreshTokenTTL,
		authRepository, time.Now, rand.Reader,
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
	)
	deviceAuthHandler := authhttp.NewDeviceHandler(deviceAuthService, time.Now)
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
	var metadataProvider adminapplication.MetadataProvider = adminmetadata.UnavailableProvider{}
	if cfg.IMDbAPIEnabled {
		metadataProvider = adminmetadata.IMDbProvider{Endpoint: cfg.IMDbAPIEndpoint, APIKey: cfg.IMDbAPIKey, ReadAccessToken: cfg.IMDbReadAccessToken}
	} else if cfg.Environment != config.EnvironmentProduction {
		metadataProvider = adminmetadata.MockProvider{}
	}
	if cfg.OMDbAPIEnabled {
		omdb := adminmetadata.OMDbProvider{Endpoint: cfg.OMDbAPIEndpoint, APIKey: cfg.OMDbAPIKey}
		if cfg.IMDbAPIEnabled {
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
	profileService := profileapplication.NewService(
		profileRepository,
		profileRepository,
		profilepassword.NewArgon2IDHasher(),
		profileredis.NewGrantStore(profileredis.NewClient(redisClient), time.Now),
	)
	profileHandler := profilehttp.NewHandler(profileService, profileService)
	catalogAccess := catalogapplication.NewAccessPolicy(profileRepository, profileService)
	catalogService := catalogapplication.NewService(catalogRepository)
	catalogHandler := cataloghttp.NewHandler(catalogService, catalogAccess)
	movieCatalogService := catalogapplication.NewMovieService(catalogRepository)
	movieCatalogHandler := cataloghttp.NewMovieHandler(movieCatalogService, catalogAccess)
	seriesCatalogHandler := cataloghttp.NewSeriesHandler(catalogapplication.NewSeriesService(catalogRepository), catalogAccess)
	playbackRepository := playbackpostgres.NewRepository(database)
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
	)
	playbackHandler := playbackhttp.NewHandler(playbackService)

	progressService := playbackapplication.NewProgressService(playbackRepository, time.Now)
	progressHandler := playbackhttp.NewProgressHandler(progressService)
	registerAuth := func(mux *http.ServeMux) {
		mux.Handle("POST /v1/auth/login", authhttp.RateLimit(authRateLimiter, "login", 10, 10*time.Minute, http.HandlerFunc(authHandler.Login)))
		if cfg.DeviceAuthEnabled {
			mux.Handle("POST /v1/auth/device/authorizations", authhttp.RateLimit(authRateLimiter, "device-begin", 10, time.Minute, http.HandlerFunc(deviceAuthHandler.Begin)))
			mux.Handle("POST /v1/auth/device/authorizations/{user_code}/approve", authhttp.RateLimit(authRateLimiter, "device-approve", 10, 10*time.Minute, http.HandlerFunc(deviceAuthHandler.Approve)))
			// Polling uses opaque high-entropy codes; keep an abuse ceiling without penalizing households behind CGNAT.
			mux.Handle("POST /v1/auth/device/token", authhttp.RateLimit(authRateLimiter, "device-poll", 1200, time.Minute, http.HandlerFunc(deviceAuthHandler.Exchange)))
		}
		mux.HandleFunc("POST /v1/admin/auth/login", adminHandler.Login)
		protected := authhttp.RequireAccessToken(tokenService)
		adminProtected := adminhttp.RequireAdmin(tokenService)
		adminMutation := func(handler http.Handler) http.Handler {
			return adminProtected(cataloghttp.NotifyOnSuccess(handler, catalogEvents.Notify))
		}
		mux.Handle("GET /v1/admin/profile-templates", adminProtected(http.HandlerFunc(adminHandler.ListProfileTemplates)))
		mux.Handle("POST /v1/admin/profile-templates", adminMutation(http.HandlerFunc(adminHandler.CreateProfileTemplate)))
		mux.Handle("PATCH /v1/admin/profile-templates/{template_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateProfileTemplate)))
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
		mux.Handle("GET /v1/channels", protected(http.HandlerFunc(catalogHandler.List)))
		mux.Handle("GET /v1/categories", protected(http.HandlerFunc(catalogHandler.ListCategories)))
		mux.Handle("GET /v1/channels/{channel_id}", protected(http.HandlerFunc(catalogHandler.Get)))
		mux.Handle("GET /v1/movies", protected(http.HandlerFunc(movieCatalogHandler.List)))
		mux.Handle("GET /v1/movies/top", protected(http.HandlerFunc(movieCatalogHandler.Top)))
		mux.Handle("GET /v1/movies/{movie_id}", protected(http.HandlerFunc(movieCatalogHandler.Get)))
		mux.Handle("GET /v1/series", protected(http.HandlerFunc(seriesCatalogHandler.List)))
		mux.Handle("GET /v1/series/{series_id}/similar", protected(http.HandlerFunc(seriesCatalogHandler.Similar)))
		mux.Handle("GET /v1/series/{series_id}", protected(http.HandlerFunc(seriesCatalogHandler.Get)))
		mux.Handle("GET /v1/episodes/{episode_id}", protected(http.HandlerFunc(seriesCatalogHandler.GetEpisode)))
		mux.Handle("GET /v1/episodes/{episode_id}/next", protected(http.HandlerFunc(seriesCatalogHandler.GetNextEpisode)))
		mux.Handle("GET /v1/catalog/events", protected(catalogEvents))
		mux.Handle("GET /v1/profiles", protected(http.HandlerFunc(profileHandler.List)))
		mux.Handle("POST /v1/profiles", protected(http.HandlerFunc(profileHandler.Create)))
		mux.Handle("PATCH /v1/profiles/{profile_id}", protected(http.HandlerFunc(profileHandler.Update)))
		mux.Handle("GET /v1/parental/settings", protected(http.HandlerFunc(profileHandler.GetSettings)))
		mux.Handle("PUT /v1/parental/settings", protected(http.HandlerFunc(profileHandler.UpdateSettings)))
		mux.Handle("GET /v1/profile-templates", protected(http.HandlerFunc(profileHandler.ListTemplates)))
		mux.Handle("PUT /v1/parental/pin", protected(authhttp.RateLimit(authRateLimiter, "parental-pin", 5, 15*time.Minute, http.HandlerFunc(profileHandler.SetPIN))))
		mux.Handle("POST /v1/parental/grants", protected(authhttp.RateLimit(authRateLimiter, "parental-grant", 5, 15*time.Minute, http.HandlerFunc(profileHandler.CreateGrant))))
		mux.Handle("POST /v1/playbacks", protected(http.HandlerFunc(playbackHandler.Create)))
		mux.Handle("PUT /v1/playbacks/{playback_id}/heartbeat", protected(http.HandlerFunc(playbackHandler.Heartbeat)))
		mux.Handle("DELETE /v1/playbacks/{playback_id}", protected(http.HandlerFunc(playbackHandler.Release)))
		mux.Handle("GET /v1/progress/{profile_id}/{content_type}/{content_id}", protected(http.HandlerFunc(progressHandler.Get)))
		mux.Handle("POST /v1/progress", protected(http.HandlerFunc(progressHandler.Save)))
		mux.Handle("GET /v1/progress/{profile_id}", protected(http.HandlerFunc(progressHandler.List)))
		mux.Handle("GET /assets/{key...}", s3store.NewAssetHandler(s3Client, cfg.S3Bucket))
	}
	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           httpapi.NewRouter(readiness, registerAuth),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownSignal, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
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
							catalogEvents.Notify()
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
}
