package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	adminintro "tecnocable-go/backend/internal/admin/adapters/intro"
	adminpostgres "tecnocable-go/backend/internal/admin/adapters/postgres"
	adminapplication "tecnocable-go/backend/internal/admin/application"
	admindomain "tecnocable-go/backend/internal/admin/domain"
	"tecnocable-go/backend/internal/platform/config"
	playbacksource "tecnocable-go/backend/internal/playback/adapters/source"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid analyzer configuration", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	database, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("analyzer database configuration failed", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	aliases := map[string]string{}
	if cfg.Environment != config.EnvironmentProduction {
		aliases["10.0.2.2"] = cfg.DevelopmentPlaybackSourceAlias
		aliases["localhost"] = cfg.DevelopmentPlaybackSourceAlias
		aliases["127.0.0.1"] = cfg.DevelopmentPlaybackSourceAlias
	}
	repository := adminpostgres.NewRepository(database, playbacksource.NewCipher(cfg.PlaybackSourceSecret))
	worker := adminapplication.NewIntroDetectionWorkerWithVisualVerifier(
		repository,
		adminintro.ChromaprintExtractor{Timeout: cfg.IntroDetectionTimeout, AnalysisLimitSeconds: cfg.IntroDetectionAnalysisSeconds, HostAliases: aliases},
		adminintro.FrameVerifier{Timeout: cfg.IntroDetectionTimeout, HostAliases: aliases},
		introDetectionWorkerOptions(cfg),
	)
	markerWorker := adminapplication.NewMarkerAnalysisWorker(
		repository,
		adminintro.FeatureExtractor{
			Timeout: cfg.IntroDetectionTimeout, HostAliases: aliases,
			Profile: introDetectionWorkerOptions(cfg).AnalysisProfile,
		},
		adminapplication.ExistingEvidenceDetector{Lookup: repository},
	)
	logger.Info("media analyzer started", "tick", cfg.IntroDetectionWorkerTick)
	for {
		introResult, introErr := worker.RunOnce(ctx)
		if introErr != nil {
			logger.Error("intro detection worker failed", "season_id", introResult.SeasonID, "error", introErr)
		} else if introResult.Processed {
			logger.Info("intro detection completed", "season_id", introResult.SeasonID, "episodes", introResult.Episodes, "detections", introResult.Detections)
		}
		markerResult, markerErr := markerWorker.RunOnce(ctx)
		if markerErr != nil {
			logger.Error("marker analysis worker failed", "job_id", markerResult.JobID, "entity_type", markerResult.EntityType, "entity_id", markerResult.EntityID, "error", markerErr)
		} else if markerResult.Processed {
			logger.Info("marker analysis completed", "job_id", markerResult.JobID, "entity_type", markerResult.EntityType, "entity_id", markerResult.EntityID, "certifications", markerResult.Certifications)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(cfg.IntroDetectionWorkerTick):
		}
	}
}

func introDetectionWorkerOptions(cfg config.Config) adminapplication.IntroDetectionWorkerOptions {
	return adminapplication.IntroDetectionWorkerOptions{
		MinimumDurationSeconds: cfg.IntroDetectionMinimumSeconds,
		MaximumDurationSeconds: cfg.IntroDetectionMaximumSeconds,
		SearchWindowSeconds:    cfg.IntroDetectionAnalysisSeconds,
		MinimumEpisodeCoverage: float64(cfg.IntroDetectionCoveragePercent) / 100,
		MaximumBitDifference:   cfg.IntroDetectionMaximumBitDifference,
		AutoApplyConfidence:    float64(cfg.IntroDetectionConfidencePercent) / 100,
		AutoApplyEnabled:       cfg.IntroV4AutoApplyEnabled,
		AnalysisProfile: admindomain.AnalysisProfile{
			ScanStrideSeconds:   int64(cfg.IntroScanStrideSeconds),
			DenseOpeningSeconds: int64(cfg.IntroDenseOpeningSeconds),
			DenseEndingSeconds:  int64(cfg.IntroDenseEndingSeconds),
			SampleSeconds:       int64(cfg.IntroSampleSeconds),
			MaximumWindows:      cfg.IntroMaximumWindowsPerEpisode,
		},
	}
}
