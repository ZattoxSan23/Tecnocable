package application

import (
	"context"
	"errors"
	"testing"
)

func TestMediaProcessingWorkerCompletesArtworkAndReportsProgress(t *testing.T) {
	repository := &processingRepositorySpy{
		jobs:   []MediaProcessingJob{{ID: "job-1", EntityType: "MOVIE", EntityID: "movie-1", JobType: ProcessingJobArtwork}},
		source: PlaybackSource{ID: "source-1", URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true},
	}
	worker := NewMediaProcessingWorker(repository, processingCaptureStub{artworkURL: "/assets/thumb.jpg"})
	result, err := worker.RunBatch(context.Background(), 2)
	if err != nil || result.Completed != 1 || repository.completed != "job-1" {
		t.Fatalf("RunBatch()=%#v,%v completed=%q", result, err, repository.completed)
	}
	if repository.artworkURL != "/assets/thumb.jpg" || len(repository.progress) == 0 {
		t.Fatalf("artwork=%q progress=%v", repository.artworkURL, repository.progress)
	}
}

func TestMediaProcessingWorkerStoresPreviewManifest(t *testing.T) {
	repository := &processingRepositorySpy{
		jobs:   []MediaProcessingJob{{ID: "job-2", EntityType: "EPISODE", EntityID: "episode-1", JobType: ProcessingJobScrubPreview}},
		source: PlaybackSource{ID: "source-1", URL: "https://vod.example/episode.mp4", Type: "MP4", Enabled: true},
	}
	preview := PreviewThumbnails{VTTURL: "/assets/previews/index.vtt", IntervalSeconds: 10, TileWidth: 320, TileHeight: 180}
	worker := NewMediaProcessingWorker(repository, processingCaptureStub{preview: preview})
	result, err := worker.RunBatch(context.Background(), 1)
	if err != nil || result.Completed != 1 || repository.preview.VTTURL != preview.VTTURL {
		t.Fatalf("RunBatch()=%#v,%v preview=%#v", result, err, repository.preview)
	}
}

func TestMediaProcessingWorkerSkipsArtworkCaptureWhenImageAlreadyExists(t *testing.T) {
	captureCalls := 0
	repository := &processingRepositorySpy{
		jobs:           []MediaProcessingJob{{ID: "job-3", EntityType: "EPISODE", EntityID: "episode-1", JobType: ProcessingJobArtwork}},
		source:         PlaybackSource{ID: "source-1", URL: "https://vod.example/episode.mp4", Type: "MP4", Enabled: true},
		artworkPresent: true,
	}
	worker := NewMediaProcessingWorker(repository, processingCaptureStub{artworkURL: "/assets/new.jpg", artworkCalls: &captureCalls})

	result, err := worker.RunBatch(context.Background(), 1)

	if err != nil || result.Completed != 1 || captureCalls != 0 || repository.setArtworkCalls != 0 || repository.sourceReads != 0 {
		t.Fatalf("RunBatch()=%#v,%v source=%d capture=%d writes=%d", result, err, repository.sourceReads, captureCalls, repository.setArtworkCalls)
	}
}

func TestMediaProcessingWorkerDoesNotReplaceArtworkWrittenDuringCapture(t *testing.T) {
	captureCalls := 0
	stored := false
	repository := &processingRepositorySpy{
		jobs:               []MediaProcessingJob{{ID: "job-4", EntityType: "MOVIE", EntityID: "movie-1", JobType: ProcessingJobArtwork}},
		source:             PlaybackSource{ID: "source-1", URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true},
		storeArtworkResult: &stored,
	}
	worker := NewMediaProcessingWorker(repository, processingCaptureStub{artworkURL: "/assets/new.jpg", artworkCalls: &captureCalls})

	result, err := worker.RunBatch(context.Background(), 1)

	if err != nil || result.Completed != 1 || captureCalls != 1 || repository.setArtworkCalls != 1 || repository.storedArtwork {
		t.Fatalf("RunBatch()=%#v,%v capture=%d writes=%d stored=%t", result, err, captureCalls, repository.setArtworkCalls, repository.storedArtwork)
	}
}

func TestMediaProcessingWorkerRecordsSafeFailure(t *testing.T) {
	repository := &processingRepositorySpy{
		jobs:   []MediaProcessingJob{{ID: "job-3", EntityType: "MOVIE", EntityID: "movie-1", JobType: ProcessingJobArtwork}},
		source: PlaybackSource{URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true},
	}
	worker := NewMediaProcessingWorker(repository, processingCaptureStub{err: errors.New("ffmpeg leaked detail")})
	result, err := worker.RunBatch(context.Background(), 1)
	if err != nil || result.Failed != 1 || repository.failed != "No se pudo preparar la portada o los fotogramas." {
		t.Fatalf("RunBatch()=%#v,%v failed=%q", result, err, repository.failed)
	}
}

type processingRepositorySpy struct {
	jobs               []MediaProcessingJob
	source             PlaybackSource
	progress           []int
	completed          string
	failed             string
	artworkURL         string
	preview            PreviewThumbnails
	artworkPresent     bool
	storeArtworkResult *bool
	setArtworkCalls    int
	storedArtwork      bool
	sourceReads        int
}

func (spy *processingRepositorySpy) ClaimMediaProcessing(context.Context, int) ([]MediaProcessingJob, error) {
	return spy.jobs, nil
}
func (spy *processingRepositorySpy) GetPlaybackSource(context.Context, string, string) (PlaybackSource, error) {
	spy.sourceReads++
	return spy.source, nil
}
func (spy *processingRepositorySpy) ArtworkPresence(context.Context, string, string) (bool, error) {
	return spy.artworkPresent, nil
}
func (spy *processingRepositorySpy) UpdateMediaProcessingProgress(_ context.Context, _ string, percent int, _ string) error {
	spy.progress = append(spy.progress, percent)
	return nil
}
func (spy *processingRepositorySpy) CompleteMediaProcessing(_ context.Context, id string) error {
	spy.completed = id
	return nil
}
func (spy *processingRepositorySpy) FailMediaProcessing(_ context.Context, _ string, safeError string) error {
	spy.failed = safeError
	return nil
}
func (spy *processingRepositorySpy) SetArtworkIfMissing(_ context.Context, _, _, artworkURL string) (bool, error) {
	spy.setArtworkCalls++
	spy.artworkURL = artworkURL
	spy.storedArtwork = spy.storeArtworkResult == nil || *spy.storeArtworkResult
	return spy.storedArtwork, nil
}
func (spy *processingRepositorySpy) SavePreviewThumbnails(_ context.Context, _, _ string, preview PreviewThumbnails) error {
	spy.preview = preview
	return nil
}

type processingCaptureStub struct {
	artworkURL   string
	preview      PreviewThumbnails
	err          error
	artworkCalls *int
}

func (stub processingCaptureStub) CaptureArtwork(context.Context, string, string, PlaybackSource, ProcessingProgress) (string, error) {
	if stub.artworkCalls != nil {
		*stub.artworkCalls++
	}
	return stub.artworkURL, stub.err
}
func (stub processingCaptureStub) CapturePreviewWithProgress(context.Context, string, string, PlaybackSource, ProcessingProgress) (PreviewThumbnails, error) {
	return stub.preview, stub.err
}
