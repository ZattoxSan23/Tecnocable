package application

import (
	"context"
	"sync"
	"time"
)

type ThumbnailCandidate struct {
	ChannelID string
	Source    PlaybackSource
}

type ThumbnailSchedule interface {
	ClaimDueThumbnailChannels(context.Context, int, time.Duration) ([]ThumbnailCandidate, error)
	MarkThumbnailSuccess(context.Context, string, string, time.Time) error
	MarkThumbnailFailure(context.Context, string, time.Time, int, time.Duration, time.Duration) error
}

type ThumbnailWorkerOptions struct {
	BatchSize        int
	Concurrency      int
	FailureThreshold int
	RetryDelay       time.Duration
	FailureBackoff   time.Duration
	GlobalPause      time.Duration
}

type ThumbnailBatchResult struct {
	Attempted int
	Succeeded int
	Failed    int
	Paused    bool
}

type ThumbnailWorker struct {
	repository  ThumbnailSchedule
	capture     ThumbnailCapture
	options     ThumbnailWorkerOptions
	now         func() time.Time
	mu          sync.Mutex
	pausedUntil time.Time
}

func NewThumbnailWorker(repository ThumbnailSchedule, capture ThumbnailCapture, options ThumbnailWorkerOptions) *ThumbnailWorker {
	return &ThumbnailWorker{repository: repository, capture: capture, options: options, now: time.Now}
}

func (worker *ThumbnailWorker) RunBatch(ctx context.Context) (ThumbnailBatchResult, error) {
	now := worker.now()
	worker.mu.Lock()
	paused := now.Before(worker.pausedUntil)
	worker.mu.Unlock()
	if paused {
		return ThumbnailBatchResult{Paused: true}, nil
	}

	candidates, err := worker.repository.ClaimDueThumbnailChannels(ctx, worker.options.BatchSize, worker.options.GlobalPause)
	if err != nil {
		return ThumbnailBatchResult{}, err
	}
	result := ThumbnailBatchResult{Attempted: len(candidates)}
	semaphore := make(chan struct{}, worker.options.Concurrency)
	var wait sync.WaitGroup
	var resultMu sync.Mutex
	for _, candidate := range candidates {
		candidate := candidate
		wait.Add(1)
		go func() {
			defer wait.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			artworkURL, captureErr := worker.capture.Capture(ctx, "CHANNEL", candidate.ChannelID, candidate.Source)
			capturedAt := worker.now()
			if captureErr == nil {
				captureErr = worker.repository.MarkThumbnailSuccess(ctx, candidate.ChannelID, artworkURL, capturedAt)
			}
			if captureErr != nil {
				_ = worker.repository.MarkThumbnailFailure(ctx, candidate.ChannelID, capturedAt, worker.options.FailureThreshold, worker.options.RetryDelay, worker.options.FailureBackoff)
			}
			resultMu.Lock()
			if captureErr == nil {
				result.Succeeded++
			} else {
				result.Failed++
			}
			resultMu.Unlock()
		}()
	}
	wait.Wait()
	if result.Failed >= worker.options.FailureThreshold {
		worker.mu.Lock()
		worker.pausedUntil = worker.now().Add(worker.options.GlobalPause)
		worker.mu.Unlock()
	}
	return result, nil
}
