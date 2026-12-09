package config

import (
	"strings"
	"testing"
	"time"
)

func TestDemoCatalogIsDisabledByDefault(t *testing.T) {
	t.Setenv("APP_ENV", EnvironmentDevelopment)
	t.Setenv("SEED_DEMO_CATALOG", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SeedDemoCatalog {
		t.Fatal("demo catalog must require explicit opt-in")
	}
}

func TestAdvertisingDemoRequiresNonProductionOptIn(t *testing.T) {
	t.Setenv("APP_ENV", EnvironmentDevelopment)
	t.Setenv("TECNOCABLE_ADVERTISING_DEMO_ENABLED", "true")
	cfg, err := Load()
	if err != nil || !cfg.AdvertisingDemoEnabled {
		t.Fatalf("development demo = %t, error = %v", cfg.AdvertisingDemoEnabled, err)
	}
	t.Setenv("APP_ENV", EnvironmentProduction)
	t.Setenv("CUSTOMER_PROVIDER", CustomerProviderSynced)
	t.Setenv("PHP_SYNC_SECRET", strings.Repeat("a", 32))
	t.Setenv("TOKEN_SIGNING_SECRET", "production-token-secret")
	t.Setenv("PLAYBACK_SOURCE_ENCRYPTION_SECRET", "production-playback-secret")
	t.Setenv("DEVICE_AUTH_ENABLED", "false")
	cfg, err = Load()
	if err != nil || cfg.AdvertisingDemoEnabled {
		t.Fatalf("production demo = %t, error = %v", cfg.AdvertisingDemoEnabled, err)
	}
}

func TestDevelopmentPlaybackSourceAlias(t *testing.T) {
	t.Setenv("DEV_PLAYBACK_SOURCE_ALIAS", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DevelopmentPlaybackSourceAlias != "host.docker.internal" {
		t.Fatalf("default alias = %q", cfg.DevelopmentPlaybackSourceAlias)
	}

	t.Setenv("DEV_PLAYBACK_SOURCE_ALIAS", "local-media")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DevelopmentPlaybackSourceAlias != "local-media" {
		t.Fatalf("configured alias = %q", cfg.DevelopmentPlaybackSourceAlias)
	}
}

func TestLocalMediaPublicBaseURL(t *testing.T) {
	t.Setenv("LOCAL_MEDIA_PUBLIC_BASE_URL", "http://192.168.0.105:8081")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LocalMediaPublicBaseURL != "http://192.168.0.105:8081" {
		t.Fatalf("public media base URL = %q", cfg.LocalMediaPublicBaseURL)
	}
}

func TestThumbnailWorkerDefaults(t *testing.T) {
	for _, name := range []string{"THUMBNAIL_WORKER_TICK", "THUMBNAIL_CAPTURE_TIMEOUT", "PREVIEW_CAPTURE_TIMEOUT", "THUMBNAIL_RETRY_DELAY", "THUMBNAIL_FAILURE_BACKOFF", "THUMBNAIL_GLOBAL_PAUSE", "THUMBNAIL_BATCH_SIZE", "THUMBNAIL_CONCURRENCY", "THUMBNAIL_FAILURE_THRESHOLD", "MEDIA_PROCESSING_WORKER_ENABLED", "MEDIA_PROCESSING_WORKER_TICK", "MEDIA_PROCESSING_BATCH_SIZE"} {
		t.Setenv(name, "")
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ThumbnailWorkerTick.String() != "1m0s" || cfg.ThumbnailCaptureTimeout.String() != "25s" || cfg.PreviewCaptureTimeout.String() != "30m0s" || cfg.ThumbnailBatchSize != 5 || cfg.ThumbnailConcurrency != 2 || cfg.ThumbnailFailureThreshold != 3 {
		t.Fatalf("unexpected thumbnail defaults: %#v", cfg)
	}
	if !cfg.MediaProcessingWorkerEnabled || cfg.MediaProcessingWorkerTick != 2*time.Second || cfg.MediaProcessingBatchSize != 2 {
		t.Fatalf("unexpected media processing defaults: %#v", cfg)
	}
}

func TestDeviceAuthorizationDefaults(t *testing.T) {
	t.Setenv("APP_ENV", EnvironmentDevelopment)
	t.Setenv("DEVICE_AUTH_ENABLED", "")
	t.Setenv("DEVICE_AUTH_VERIFICATION_URL", "")
	t.Setenv("DEVICE_AUTH_TTL", "")
	t.Setenv("DEVICE_AUTH_POLL_INTERVAL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.DeviceAuthEnabled || cfg.DeviceAuthTTL != 10*time.Minute || cfg.DeviceAuthPollInterval != 3*time.Second {
		t.Fatalf("unexpected device auth defaults: %#v", cfg)
	}
}

func TestIntroSegmentMapDefaults(t *testing.T) {
	for _, name := range []string{"INTRO_DETECTION_WORKER_TICK", "INTRO_SCAN_STRIDE_SECONDS", "INTRO_DENSE_OPENING_SECONDS", "INTRO_DENSE_ENDING_SECONDS", "INTRO_SAMPLE_SECONDS", "INTRO_MAX_WINDOWS_PER_EPISODE"} {
		t.Setenv(name, "")
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IntroDetectionWorkerTick != 5*time.Second || cfg.IntroScanStrideSeconds != 45 || cfg.IntroDenseOpeningSeconds != 720 || cfg.IntroDenseEndingSeconds != 720 || cfg.IntroSampleSeconds != 24 || cfg.IntroMaximumWindowsPerEpisode != 160 || cfg.IntroV3AutoApplyEnabled {
		t.Fatalf("unexpected intro map profile: %#v", cfg)
	}
}

func TestProductionDeviceAuthorizationRequiresHTTPSVerificationURL(t *testing.T) {
	t.Setenv("APP_ENV", EnvironmentProduction)
	t.Setenv("CUSTOMER_PROVIDER", CustomerProviderSynced)
	t.Setenv("PHP_SYNC_SECRET", strings.Repeat("a", 32))
	t.Setenv("TOKEN_SIGNING_SECRET", "production-token-secret")
	t.Setenv("PLAYBACK_SOURCE_ENCRYPTION_SECRET", "production-playback-secret")
	t.Setenv("DEVICE_AUTH_ENABLED", "true")
	t.Setenv("DEVICE_AUTH_VERIFICATION_URL", "http://go.tecnocable.pe/activate")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DEVICE_AUTH_VERIFICATION_URL") {
		t.Fatalf("Load() error = %v, want secure verification URL error", err)
	}
}

func TestProductionRejectsDevWhatsAppRecipient(t *testing.T) {
	t.Setenv("APP_ENV", EnvironmentProduction)
	t.Setenv("CUSTOMER_PROVIDER", CustomerProviderSynced)
	t.Setenv("PHP_SYNC_SECRET", strings.Repeat("a", 32))
	t.Setenv("TOKEN_SIGNING_SECRET", "production-token-secret")
	t.Setenv("PLAYBACK_SOURCE_ENCRYPTION_SECRET", "production-playback-secret")
	t.Setenv("DEVICE_AUTH_ENABLED", "false")
	t.Setenv("TECNOCABLE_WA_TEST_RECIPIENT", "+51900000000")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "TECNOCABLE_WA_TEST_RECIPIENT") {
		t.Fatalf("Load() error = %v, want production recipient rejection", err)
	}
}

func TestWhatsAppDeliveryRequiresSyncedCustomerProviderEvenOnLAN(t *testing.T) {
	t.Setenv("APP_ENV", "staging")
	t.Setenv("CUSTOMER_PROVIDER", CustomerProviderSimulated)
	t.Setenv("TC_WHATSAPP_ENABLED", "true")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "CUSTOMER_PROVIDER=synced") {
		t.Fatalf("enabled WhatsApp with simulated customer provider: %v", err)
	}
	t.Setenv("CUSTOMER_PROVIDER", CustomerProviderSynced)
	if _, err := Load(); err != nil {
		t.Fatalf("synced LAN provider: %v", err)
	}
}

func TestWhatsAppEnablementUsesOneParsedValueForValidationAndWiring(t *testing.T) {
	t.Setenv("APP_ENV", EnvironmentStaging)
	t.Setenv("CUSTOMER_PROVIDER", CustomerProviderSynced)
	for _, value := range []string{"true", "TRUE", "1"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("TC_WHATSAPP_ENABLED", value)
			cfg, err := Load()
			if err != nil || !cfg.WhatsAppEnabled {
				t.Fatalf("enablement %q: cfg=%t err=%v", value, cfg.WhatsAppEnabled, err)
			}
		})
	}
	t.Setenv("TC_WHATSAPP_ENABLED", "false")
	cfg, err := Load()
	if err != nil || cfg.WhatsAppEnabled {
		t.Fatalf("disabled cfg=%t err=%v", cfg.WhatsAppEnabled, err)
	}
}

func TestVODPreparationNeedsPublicDeliveryBase(t *testing.T) {
	t.Setenv("VOD_PREPARATION_ENABLED", "true")
	t.Setenv("VOD_PUBLIC_BASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("VOD enabled without reachable private delivery endpoint")
	}
}
