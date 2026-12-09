package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	EnvironmentDevelopment = "development"
	EnvironmentStaging     = "staging"
	EnvironmentProduction  = "production"

	CustomerProviderSimulated = "simulated"
	CustomerProviderPHP       = "php"
	CustomerProviderSynced    = "synced"
)

type Config struct {
	VODPreparationEnabled              bool
	VODPublicBaseURL                   string
	VODMaxBytes                        int64
	VODTimeout, VODMaxDuration         time.Duration
	VODConcurrency                     int
	Environment                        string
	HTTPAddress                        string
	DatabaseURL                        string
	RedisAddress                       string
	S3Endpoint                         string
	S3AccessKey                        string
	S3SecretKey                        string
	S3Bucket                           string
	S3UseTLS                           bool
	MigrationsDirectory                string
	TokenSigningSecret                 string
	CustomerProvider                   string
	PHPCustomerBaseURL                 string
	WhatsAppEnabled                    bool
	WhatsAppTestRecipient              string
	AccessTokenTTL                     time.Duration
	RefreshTokenTTL                    time.Duration
	AdultGrantTTL                      time.Duration
	PlaybackHeartbeatInterval          time.Duration
	PlaybackLeaseTTL                   time.Duration
	PlaybackSourceSecret               string
	SeedDemoCatalog                    bool
	AdvertisingDemoEnabled             bool
	TMDbAPIEnabled                     bool
	TMDbAPIEndpoint                    string
	TMDbAPIKey                         string
	TMDbReadAccessToken                string
	IMDbAPIEnabled                     bool
	IMDbAPIEndpoint                    string
	IMDbAPIKey                         string
	IMDbReadAccessToken                string
	OMDbAPIEnabled                     bool
	OMDbAPIEndpoint                    string
	OMDbAPIKey                         string
	AdminBootstrapUsername             string
	AdminBootstrapPassword             string
	AllowPrivatePlaybackSources        bool
	DevelopmentPlaybackSourceAlias     string
	LocalMediaPublicBaseURL            string
	ThumbnailWorkerEnabled             bool
	ThumbnailWorkerTick                time.Duration
	ThumbnailCaptureTimeout            time.Duration
	PreviewCaptureTimeout              time.Duration
	MediaProcessingWorkerEnabled       bool
	MediaProcessingWorkerTick          time.Duration
	MediaProcessingBatchSize           int
	ThumbnailRetryDelay                time.Duration
	ThumbnailFailureBackoff            time.Duration
	ThumbnailGlobalPause               time.Duration
	ThumbnailBatchSize                 int
	ThumbnailConcurrency               int
	ThumbnailFailureThreshold          int
	DeviceAuthEnabled                  bool
	DeviceAuthVerificationURL          string
	DeviceAuthTTL                      time.Duration
	DeviceAuthPollInterval             time.Duration
	IntroDetectionWorkerEnabled        bool
	IntroDetectionWorkerTick           time.Duration
	IntroDetectionTimeout              time.Duration
	IntroDetectionAnalysisSeconds      int
	IntroDetectionMinimumSeconds       int
	IntroDetectionMaximumSeconds       int
	IntroDetectionMaximumBitDifference int
	IntroDetectionCoveragePercent      int
	IntroDetectionConfidencePercent    int
	IntroScanStrideSeconds             int
	IntroDenseOpeningSeconds           int
	IntroDenseEndingSeconds            int
	IntroSampleSeconds                 int
	IntroMaximumWindowsPerEpisode      int
	IntroV3AutoApplyEnabled            bool
	IntroV4AutoApplyEnabled            bool
}

func Load() (Config, error) {
	cfg := Config{
		VODPreparationEnabled:          boolFromEnv("VOD_PREPARATION_ENABLED", false),
		VODPublicBaseURL:               strings.TrimRight(strings.TrimSpace(os.Getenv("VOD_PUBLIC_BASE_URL")), "/"),
		Environment:                    envOrDefault("APP_ENV", EnvironmentDevelopment),
		HTTPAddress:                    envOrDefaultPreserveCase("HTTP_ADDR", ":8080"),
		DatabaseURL:                    envOrDefaultPreserveCase("DATABASE_URL", "postgres://tecnocable:tecnocable@postgres:5432/tecnocable_go?sslmode=disable"),
		RedisAddress:                   envOrDefaultPreserveCase("REDIS_ADDR", "redis:6379"),
		S3Endpoint:                     envOrDefaultPreserveCase("S3_ENDPOINT", "minio:9000"),
		S3AccessKey:                    envOrDefaultPreserveCase("S3_ACCESS_KEY", "tecnocable"),
		S3SecretKey:                    envOrDefaultPreserveCase("S3_SECRET_KEY", "tecnocable-development"),
		S3Bucket:                       envOrDefaultPreserveCase("S3_BUCKET", "tecnocable-assets"),
		S3UseTLS:                       strings.EqualFold(strings.TrimSpace(os.Getenv("S3_USE_TLS")), "true"),
		MigrationsDirectory:            envOrDefaultPreserveCase("MIGRATIONS_DIR", "migrations"),
		TokenSigningSecret:             envOrDefaultPreserveCase("TOKEN_SIGNING_SECRET", "development-token-signing-secret"),
		CustomerProvider:               envOrDefault("CUSTOMER_PROVIDER", CustomerProviderSimulated),
		PHPCustomerBaseURL:             strings.TrimSpace(os.Getenv("PHP_CUSTOMER_BASE_URL")),
		WhatsAppEnabled:                boolFromEnv("TC_WHATSAPP_ENABLED", false),
		WhatsAppTestRecipient:          strings.TrimSpace(os.Getenv("TECNOCABLE_WA_TEST_RECIPIENT")),
		PlaybackSourceSecret:           envOrDefaultPreserveCase("PLAYBACK_SOURCE_ENCRYPTION_SECRET", "development-playback-source-secret"),
		SeedDemoCatalog:                boolFromEnv("SEED_DEMO_CATALOG", false),
		AdvertisingDemoEnabled:         boolFromEnv("TECNOCABLE_ADVERTISING_DEMO_ENABLED", false),
		TMDbAPIEnabled:                 boolFromEnv("TMDB_API_ENABLED", false),
		TMDbAPIEndpoint:                envOrDefaultPreserveCase("TMDB_API_ENDPOINT", "https://api.themoviedb.org/3"),
		TMDbAPIKey:                     strings.TrimSpace(os.Getenv("TMDB_API_KEY")),
		TMDbReadAccessToken:            strings.TrimSpace(os.Getenv("TMDB_READ_ACCESS_TOKEN")),
		IMDbAPIEnabled:                 boolFromEnv("IMDB_API_ENABLED", false),
		IMDbAPIEndpoint:                strings.TrimSpace(os.Getenv("IMDB_API_ENDPOINT")),
		IMDbAPIKey:                     strings.TrimSpace(os.Getenv("IMDB_API_KEY")),
		IMDbReadAccessToken:            strings.TrimSpace(os.Getenv("IMDB_READ_ACCESS_TOKEN")),
		OMDbAPIEnabled:                 boolFromEnv("OMDB_API_ENABLED", false),
		OMDbAPIEndpoint:                strings.TrimSpace(os.Getenv("OMDB_API_ENDPOINT")),
		OMDbAPIKey:                     strings.TrimSpace(os.Getenv("OMDB_API_KEY")),
		AdminBootstrapUsername:         strings.TrimSpace(os.Getenv("ADMIN_BOOTSTRAP_USERNAME")),
		AdminBootstrapPassword:         strings.TrimSpace(os.Getenv("ADMIN_BOOTSTRAP_PASSWORD")),
		AllowPrivatePlaybackSources:    boolFromEnv("ALLOW_PRIVATE_PLAYBACK_SOURCES", false),
		DevelopmentPlaybackSourceAlias: envOrDefaultPreserveCase("DEV_PLAYBACK_SOURCE_ALIAS", "host.docker.internal"),
		LocalMediaPublicBaseURL:        strings.TrimSpace(os.Getenv("LOCAL_MEDIA_PUBLIC_BASE_URL")),
		ThumbnailWorkerEnabled:         boolFromEnv("THUMBNAIL_WORKER_ENABLED", true),
		MediaProcessingWorkerEnabled:   boolFromEnv("MEDIA_PROCESSING_WORKER_ENABLED", true),
		DeviceAuthEnabled:              boolFromEnv("DEVICE_AUTH_ENABLED", true),
		DeviceAuthVerificationURL:      envOrDefaultPreserveCase("DEVICE_AUTH_VERIFICATION_URL", "http://localhost:8088/activate"),
		IntroDetectionWorkerEnabled:    boolFromEnv("INTRO_DETECTION_WORKER_ENABLED", true),
		IntroV3AutoApplyEnabled:        boolFromEnv("INTRO_DETECTION_V3_AUTO_APPLY_ENABLED", false),
		IntroV4AutoApplyEnabled:        boolFromEnv("INTRO_DETECTION_V4_AUTO_APPLY_ENABLED", false),
	}

	var err error
	if cfg.AccessTokenTTL, err = durationFromEnv("ACCESS_TOKEN_TTL", 15*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.RefreshTokenTTL, err = durationFromEnv("REFRESH_TOKEN_TTL", 720*time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.AdultGrantTTL, err = durationFromEnv("ADULT_GRANT_TTL", 15*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.PlaybackHeartbeatInterval, err = durationFromEnv("PLAYBACK_HEARTBEAT_INTERVAL", 30*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.PlaybackLeaseTTL, err = durationFromEnv("PLAYBACK_LEASE_TTL", 90*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.ThumbnailWorkerTick, err = durationFromEnv("THUMBNAIL_WORKER_TICK", time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.ThumbnailCaptureTimeout, err = durationFromEnv("THUMBNAIL_CAPTURE_TIMEOUT", 25*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.PreviewCaptureTimeout, err = durationFromEnv("PREVIEW_CAPTURE_TIMEOUT", 30*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.MediaProcessingWorkerTick, err = durationFromEnv("MEDIA_PROCESSING_WORKER_TICK", 2*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.MediaProcessingBatchSize, err = positiveIntFromEnv("MEDIA_PROCESSING_BATCH_SIZE", 2); err != nil {
		return Config{}, err
	}
	if cfg.ThumbnailRetryDelay, err = durationFromEnv("THUMBNAIL_RETRY_DELAY", time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.ThumbnailFailureBackoff, err = durationFromEnv("THUMBNAIL_FAILURE_BACKOFF", 2*time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.ThumbnailGlobalPause, err = durationFromEnv("THUMBNAIL_GLOBAL_PAUSE", 5*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.ThumbnailBatchSize, err = positiveIntFromEnv("THUMBNAIL_BATCH_SIZE", 5); err != nil {
		return Config{}, err
	}
	if cfg.ThumbnailConcurrency, err = positiveIntFromEnv("THUMBNAIL_CONCURRENCY", 2); err != nil {
		return Config{}, err
	}
	if cfg.ThumbnailFailureThreshold, err = positiveIntFromEnv("THUMBNAIL_FAILURE_THRESHOLD", 3); err != nil {
		return Config{}, err
	}
	if cfg.DeviceAuthTTL, err = durationFromEnv("DEVICE_AUTH_TTL", 10*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.DeviceAuthPollInterval, err = durationFromEnv("DEVICE_AUTH_POLL_INTERVAL", 3*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionWorkerTick, err = durationFromEnv("INTRO_DETECTION_WORKER_TICK", 5*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionTimeout, err = durationFromEnv("INTRO_DETECTION_TIMEOUT", 20*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionAnalysisSeconds, err = positiveIntFromEnv("INTRO_DETECTION_ANALYSIS_SECONDS", 7200); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionMinimumSeconds, err = positiveIntFromEnv("INTRO_DETECTION_MIN_SECONDS", 8); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionMaximumSeconds, err = positiveIntFromEnv("INTRO_DETECTION_MAX_SECONDS", 600); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionMaximumBitDifference, err = positiveIntFromEnv("INTRO_DETECTION_MAX_BIT_DIFFERENCE", 10); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionCoveragePercent, err = percentageFromEnv("INTRO_DETECTION_COVERAGE_PERCENT", 75); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionConfidencePercent, err = percentageFromEnv("INTRO_DETECTION_CONFIDENCE_PERCENT", 99); err != nil {
		return Config{}, err
	}
	if cfg.IntroScanStrideSeconds, err = positiveIntFromEnv("INTRO_SCAN_STRIDE_SECONDS", 45); err != nil {
		return Config{}, err
	}
	if cfg.IntroDenseOpeningSeconds, err = positiveIntFromEnv("INTRO_DENSE_OPENING_SECONDS", 720); err != nil {
		return Config{}, err
	}
	if cfg.IntroDenseEndingSeconds, err = positiveIntFromEnv("INTRO_DENSE_ENDING_SECONDS", 720); err != nil {
		return Config{}, err
	}
	if cfg.IntroSampleSeconds, err = positiveIntFromEnv("INTRO_SAMPLE_SECONDS", 24); err != nil {
		return Config{}, err
	}
	if cfg.IntroMaximumWindowsPerEpisode, err = positiveIntFromEnv("INTRO_MAX_WINDOWS_PER_EPISODE", 160); err != nil {
		return Config{}, err
	}
	if cfg.IntroDetectionMaximumSeconds < cfg.IntroDetectionMinimumSeconds || cfg.IntroDetectionAnalysisSeconds < cfg.IntroDetectionMaximumSeconds {
		return Config{}, errors.New("intro detection durations must satisfy minimum <= maximum <= analysis window")
	}
	if cfg.IntroScanStrideSeconds < 10 || cfg.IntroSampleSeconds < 8 || cfg.IntroSampleSeconds > cfg.IntroScanStrideSeconds || cfg.IntroMaximumWindowsPerEpisode < 8 {
		return Config{}, errors.New("intro segment map configuration is outside safe bounds")
	}
	if cfg.DeviceAuthTTL <= cfg.DeviceAuthPollInterval {
		return Config{}, errors.New("DEVICE_AUTH_TTL must be longer than DEVICE_AUTH_POLL_INTERVAL")
	}
	if cfg.ThumbnailConcurrency > cfg.ThumbnailBatchSize {
		return Config{}, errors.New("THUMBNAIL_CONCURRENCY must not exceed THUMBNAIL_BATCH_SIZE")
	}

	if cfg.PlaybackLeaseTTL <= cfg.PlaybackHeartbeatInterval {
		return Config{}, errors.New("PLAYBACK_LEASE_TTL must be longer than PLAYBACK_HEARTBEAT_INTERVAL")
	}
	if cfg.WhatsAppEnabled && cfg.CustomerProvider != CustomerProviderSynced {
		return Config{}, errors.New("TC_WHATSAPP_ENABLED requires CUSTOMER_PROVIDER=synced")
	}
	if cfg.Environment == EnvironmentProduction {
		cfg.AdvertisingDemoEnabled = false
		if cfg.WhatsAppTestRecipient != "" {
			return Config{}, errors.New("production forbids TECNOCABLE_WA_TEST_RECIPIENT")
		}
		if cfg.AllowPrivatePlaybackSources {
			return Config{}, errors.New("production forbids ALLOW_PRIVATE_PLAYBACK_SOURCES")
		}
		if cfg.CustomerProvider != CustomerProviderSynced {
			return Config{}, errors.New("production requires CUSTOMER_PROVIDER=synced")
		}
		if len(os.Getenv("PHP_SYNC_SECRET")) < 32 {
			return Config{}, errors.New("production requires PHP_SYNC_SECRET of at least 32 bytes")
		}
		if strings.TrimSpace(os.Getenv("TOKEN_SIGNING_SECRET")) == "" {
			return Config{}, errors.New("production requires TOKEN_SIGNING_SECRET")
		}
		if strings.TrimSpace(os.Getenv("PLAYBACK_SOURCE_ENCRYPTION_SECRET")) == "" {
			return Config{}, errors.New("production requires PLAYBACK_SOURCE_ENCRYPTION_SECRET")
		}
		if strings.TrimSpace(os.Getenv("SEED_DEMO_CATALOG")) == "" {
			cfg.SeedDemoCatalog = false
		}
		if cfg.IMDbAPIEnabled && (cfg.IMDbAPIEndpoint == "" || (cfg.IMDbAPIKey == "" && cfg.IMDbReadAccessToken == "")) {
			return Config{}, errors.New("production metadata requires endpoint and API credential")
		}
		if cfg.DeviceAuthEnabled {
			verificationURL, err := url.Parse(cfg.DeviceAuthVerificationURL)
			if err != nil || verificationURL.Scheme != "https" || verificationURL.Host == "" {
				return Config{}, errors.New("production requires HTTPS DEVICE_AUTH_VERIFICATION_URL")
			}
		}
	}

	if cfg.VODPreparationEnabled {
		base, parseErr := url.Parse(cfg.VODPublicBaseURL)
		if parseErr != nil || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" || (base.Scheme != "https" && !(cfg.Environment != EnvironmentProduction && base.Scheme == "http")) {
			return Config{}, errors.New("VOD_PUBLIC_BASE_URL must be a reachable HTTPS API origin")
		}
		if cfg.VODConcurrency, err = positiveIntFromEnv("VOD_CONCURRENCY", 1); err != nil {
			return Config{}, err
		}
		size, sizeErr := positiveIntFromEnv("VOD_MAX_BYTES", 8<<30)
		if sizeErr != nil {
			return Config{}, sizeErr
		}
		cfg.VODMaxBytes = int64(size)
		if cfg.VODTimeout, err = durationFromEnv("VOD_TIMEOUT", 6*time.Hour); err != nil {
			return Config{}, err
		}
		if cfg.VODMaxDuration, err = durationFromEnv("VOD_MAX_DURATION", 6*time.Hour); err != nil {
			return Config{}, err
		}
		if cfg.VODMaxBytes < 1024 || cfg.VODMaxBytes > 1<<50 || cfg.VODConcurrency > 8 || cfg.VODTimeout <= 0 || cfg.VODMaxDuration <= 0 || cfg.VODMaxDuration > 10*time.Hour {
			return Config{}, errors.New("invalid VOD limits")
		}
	}
	return cfg, nil
}

func boolFromEnv(name string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return strings.EqualFold(value, "true") || value == "1"
}

func durationFromEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("%s must be a positive Go duration", name)
	}
	return duration, nil
}

func positiveIntFromEnv(name string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return parsed, nil
}

func percentageFromEnv(name string, fallback int) (int, error) {
	value, err := positiveIntFromEnv(name, fallback)
	if err != nil || value > 100 {
		return 0, fmt.Errorf("%s must be between 1 and 100", name)
	}
	return value, nil
}

func envOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return strings.ToLower(value)
	}
	return fallback
}

func envOrDefaultPreserveCase(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
