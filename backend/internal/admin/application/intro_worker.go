package application

import (
	"context"
	"errors"
	"fmt"

	"tecnocable-go/backend/internal/admin/domain"
)

var ErrNoIntroDetectionJob = errors.New("no intro detection job")

type IntroDetectionEpisode struct {
	ID     string
	Source PlaybackSource
}

type IntroDetectionJob struct {
	SeasonID string
	Episodes []IntroDetectionEpisode
}

type IntroDetectionRepository interface {
	ClaimIntroDetectionJob(context.Context) (IntroDetectionJob, error)
	CompleteIntroDetection(context.Context, string, []domain.IntroDetection, float64) error
	FailIntroDetection(context.Context, string, error) error
}

type AudioFingerprintExtractor interface {
	Extract(context.Context, string, PlaybackSource) (domain.EpisodeFingerprint, error)
}

type IntroDetectionWorkerOptions struct {
	MinimumDurationSeconds int
	MaximumDurationSeconds int
	SearchWindowSeconds    int
	MinimumEpisodeCoverage float64
	MaximumBitDifference   int
	AutoApplyConfidence    float64
}

type IntroDetectionBatchResult struct {
	Processed  bool
	SeasonID   string
	Episodes   int
	Detections int
}

type IntroDetectionWorker struct {
	repository IntroDetectionRepository
	extractor  AudioFingerprintExtractor
	options    IntroDetectionWorkerOptions
}

func NewIntroDetectionWorker(repository IntroDetectionRepository, extractor AudioFingerprintExtractor, options IntroDetectionWorkerOptions) *IntroDetectionWorker {
	if options.MinimumDurationSeconds <= 0 {
		options.MinimumDurationSeconds = 20
	}
	if options.MaximumDurationSeconds < options.MinimumDurationSeconds {
		options.MaximumDurationSeconds = 180
	}
	if options.SearchWindowSeconds < options.MaximumDurationSeconds {
		options.SearchWindowSeconds = 600
	}
	if options.MinimumEpisodeCoverage <= 0 || options.MinimumEpisodeCoverage > 1 {
		options.MinimumEpisodeCoverage = 0.66
	}
	if options.MaximumBitDifference < 0 {
		options.MaximumBitDifference = 10
	}
	if options.AutoApplyConfidence <= 0 || options.AutoApplyConfidence > 1 {
		options.AutoApplyConfidence = 0.9
	}
	return &IntroDetectionWorker{repository: repository, extractor: extractor, options: options}
}

func (worker *IntroDetectionWorker) RunOnce(ctx context.Context) (IntroDetectionBatchResult, error) {
	job, err := worker.repository.ClaimIntroDetectionJob(ctx)
	if errors.Is(err, ErrNoIntroDetectionJob) {
		return IntroDetectionBatchResult{}, nil
	}
	if err != nil {
		return IntroDetectionBatchResult{}, err
	}
	result := IntroDetectionBatchResult{Processed: true, SeasonID: job.SeasonID, Episodes: len(job.Episodes)}
	fingerprints := make([]domain.EpisodeFingerprint, 0, len(job.Episodes))
	for _, episode := range job.Episodes {
		fingerprint, extractErr := worker.extractor.Extract(ctx, episode.ID, episode.Source)
		if extractErr != nil {
			err = fmt.Errorf("extract episode %s fingerprint: %w", episode.ID, extractErr)
			_ = worker.repository.FailIntroDetection(ctx, job.SeasonID, err)
			return result, err
		}
		fingerprints = append(fingerprints, fingerprint)
	}
	detections := domain.DetectSeasonIntros(fingerprints, domain.IntroDetectionOptions{
		MinimumDurationSeconds: worker.options.MinimumDurationSeconds,
		MaximumDurationSeconds: worker.options.MaximumDurationSeconds,
		SearchWindowSeconds:    worker.options.SearchWindowSeconds,
		MinimumEpisodeCoverage: worker.options.MinimumEpisodeCoverage,
		MaximumBitDifference:   worker.options.MaximumBitDifference,
	})
	credits := domain.DetectSeasonCredits(fingerprints, domain.IntroDetectionOptions{
		MinimumDurationSeconds: worker.options.MinimumDurationSeconds,
		MaximumDurationSeconds: worker.options.MaximumDurationSeconds,
		SearchWindowSeconds:    worker.options.SearchWindowSeconds,
		MinimumEpisodeCoverage: worker.options.MinimumEpisodeCoverage,
		MaximumBitDifference:   worker.options.MaximumBitDifference,
	})
	for i := range credits {
		credits[i].IsCredits = true
	}
	detections = append(detections, credits...)
	if err := worker.repository.CompleteIntroDetection(ctx, job.SeasonID, detections, worker.options.AutoApplyConfidence); err != nil {
		return result, err
	}
	result.Detections = len(detections)
	return result, nil
}
