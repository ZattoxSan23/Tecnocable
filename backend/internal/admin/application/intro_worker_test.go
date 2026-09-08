package application

import (
	"context"
	"errors"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
)

func TestIntroDetectionWorkerStoresPerEpisodeMarks(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{
		SeasonID: "season-1",
		Episodes: []IntroDetectionEpisode{
			{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
			{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
		},
	}}
	worker := NewIntroDetectionWorker(repository, fingerprintExtractorStub{items: map[string]domain.EpisodeFingerprint{
		"https://vod.example/e1.mp4": {Values: append(sequenceForWorker(1, 10), sequenceForWorker(10_000, 30)...), SecondsPerFingerprint: 1},
		"https://vod.example/e2.mp4": {Values: append(sequenceForWorker(2, 20), sequenceForWorker(10_000, 30)...), SecondsPerFingerprint: 1},
	}}, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0, AutoApplyConfidence: 0.9})

	result, err := worker.RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	intros := 0
	for _, detection := range repository.saved {
		if !detection.IsCredits {
			intros++
		}
	}
	if !result.Processed || intros != 2 || repository.saved[0].Confidence < 0.9 {
		t.Fatalf("RunOnce()=%#v saved=%#v", result, repository.saved)
	}
}

func TestIntroDetectionWorkerHasNoWork(t *testing.T) {
	worker := NewIntroDetectionWorker(&introRepositoryStub{claimErr: ErrNoIntroDetectionJob}, fingerprintExtractorStub{}, IntroDetectionWorkerOptions{})
	result, err := worker.RunOnce(context.Background())
	if err != nil || result.Processed {
		t.Fatalf("RunOnce()=%#v,%v", result, err)
	}
}

type introRepositoryStub struct {
	job      IntroDetectionJob
	claimErr error
	saved    []domain.IntroDetection
}

func (stub *introRepositoryStub) ClaimIntroDetectionJob(context.Context) (IntroDetectionJob, error) {
	return stub.job, stub.claimErr
}
func (stub *introRepositoryStub) CompleteIntroDetection(_ context.Context, _ string, detections []domain.IntroDetection, _ float64) error {
	stub.saved = detections
	return nil
}
func (stub *introRepositoryStub) FailIntroDetection(context.Context, string, error) error { return nil }

type fingerprintExtractorStub struct {
	items map[string]domain.EpisodeFingerprint
	err   error
}

func (stub fingerprintExtractorStub) Extract(_ context.Context, episodeID string, source PlaybackSource) (domain.EpisodeFingerprint, error) {
	if stub.err != nil {
		return domain.EpisodeFingerprint{}, stub.err
	}
	item, ok := stub.items[source.URL]
	if !ok {
		return domain.EpisodeFingerprint{}, errors.New("missing fixture")
	}
	item.EpisodeID = episodeID
	return item, nil
}

func sequenceForWorker(start uint32, count int) []uint32 {
	values := make([]uint32, count)
	for index := range values {
		values[index] = start + uint32(index*7919)
	}
	return values
}
