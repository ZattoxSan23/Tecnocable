package application

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestThumbnailWorkerLimitsBatchAndFFmpegConcurrency(t *testing.T) {
	repository := &thumbnailScheduleStub{candidates: thumbnailCandidates(8)}
	capture := &countingThumbnailCapture{delay: 5 * time.Millisecond}
	worker := NewThumbnailWorker(repository, capture, ThumbnailWorkerOptions{
		BatchSize: 5, Concurrency: 2, FailureThreshold: 3,
		RetryDelay: time.Minute, FailureBackoff: 2 * time.Hour, GlobalPause: 5 * time.Minute,
	})

	result, err := worker.RunBatch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Attempted != 5 || result.Succeeded != 5 || result.Failed != 0 {
		t.Fatalf("RunBatch()=%#v", result)
	}
	if capture.maxConcurrent > 2 {
		t.Fatalf("max concurrent captures=%d, want <=2", capture.maxConcurrent)
	}
	if repository.claimLimit != 5 || len(repository.successes) != 5 {
		t.Fatalf("claim limit=%d successes=%d", repository.claimLimit, len(repository.successes))
	}
}

func TestThumbnailWorkerPausesGloballyAfterSeveralFailures(t *testing.T) {
	now := time.Date(2026, 8, 29, 12, 0, 0, 0, time.UTC)
	repository := &thumbnailScheduleStub{candidates: thumbnailCandidates(3)}
	capture := &countingThumbnailCapture{err: errors.New("stream unavailable")}
	worker := NewThumbnailWorker(repository, capture, ThumbnailWorkerOptions{
		BatchSize: 5, Concurrency: 2, FailureThreshold: 3,
		RetryDelay: time.Minute, FailureBackoff: 2 * time.Hour, GlobalPause: 5 * time.Minute,
	})
	worker.now = func() time.Time { return now }

	first, err := worker.RunBatch(context.Background())
	if err != nil || first.Failed != 3 {
		t.Fatalf("first RunBatch()=%#v,%v", first, err)
	}
	second, err := worker.RunBatch(context.Background())
	if err != nil || !second.Paused || repository.claims != 1 {
		t.Fatalf("second RunBatch()=%#v,%v claims=%d", second, err, repository.claims)
	}
}

func thumbnailCandidates(count int) []ThumbnailCandidate {
	items := make([]ThumbnailCandidate, count)
	for index := range items {
		items[index] = ThumbnailCandidate{ChannelID: string(rune('a' + index)), Source: PlaybackSource{Type: "HLS", URL: "https://cdn.example/live.m3u8", Enabled: true}}
	}
	return items
}

type thumbnailScheduleStub struct {
	mu         sync.Mutex
	candidates []ThumbnailCandidate
	claimLimit int
	claims     int
	successes  []string
	failures   []string
}

func (stub *thumbnailScheduleStub) ClaimDueThumbnailChannels(_ context.Context, limit int, _ time.Duration) ([]ThumbnailCandidate, error) {
	stub.mu.Lock()
	defer stub.mu.Unlock()
	stub.claimLimit = limit
	stub.claims++
	if len(stub.candidates) > limit {
		return append([]ThumbnailCandidate(nil), stub.candidates[:limit]...), nil
	}
	return append([]ThumbnailCandidate(nil), stub.candidates...), nil
}
func (stub *thumbnailScheduleStub) MarkThumbnailSuccess(_ context.Context, id, _ string, _ time.Time) error {
	stub.mu.Lock()
	defer stub.mu.Unlock()
	stub.successes = append(stub.successes, id)
	return nil
}
func (stub *thumbnailScheduleStub) MarkThumbnailFailure(_ context.Context, id string, _ time.Time, _ int, _, _ time.Duration) error {
	stub.mu.Lock()
	defer stub.mu.Unlock()
	stub.failures = append(stub.failures, id)
	return nil
}

type countingThumbnailCapture struct {
	mu            sync.Mutex
	concurrent    int
	maxConcurrent int
	delay         time.Duration
	err           error
}

func (capture *countingThumbnailCapture) Capture(_ context.Context, _, entityID string, _ PlaybackSource) (string, error) {
	capture.mu.Lock()
	capture.concurrent++
	if capture.concurrent > capture.maxConcurrent {
		capture.maxConcurrent = capture.concurrent
	}
	capture.mu.Unlock()
	time.Sleep(capture.delay)
	capture.mu.Lock()
	capture.concurrent--
	capture.mu.Unlock()
	if capture.err != nil {
		return "", capture.err
	}
	return "/assets/thumbnails/channels/" + entityID + ".jpg", nil
}
