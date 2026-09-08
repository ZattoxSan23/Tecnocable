package application

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

const (
	ProcessingJobArtwork      = "ARTWORK_CAPTURE"
	ProcessingJobScrubPreview = "SCRUB_PREVIEW"

	ProcessingStatusPending   = "PENDING"
	ProcessingStatusRunning   = "RUNNING"
	ProcessingStatusCompleted = "COMPLETED"
	ProcessingStatusFailed    = "FAILED"
)

type MediaProcessingJob struct {
	ID              string     `json:"id"`
	EntityType      string     `json:"entity_type"`
	EntityID        string     `json:"entity_id"`
	JobType         string     `json:"job_type"`
	Status          string     `json:"status"`
	ProgressPercent int        `json:"progress_percent"`
	Stage           string     `json:"stage"`
	SafeError       string     `json:"error,omitempty"`
	Attempts        int        `json:"attempts"`
	RequestedAt     time.Time  `json:"requested_at"`
	StartedAt       *time.Time `json:"started_at,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

type MediaProcessingQueueResult struct {
	QueuedJobTypes   []string `json:"queued_job_types"`
	ArtworkPreserved bool     `json:"artwork_preserved"`
}

type ProcessingProgress func(percent int, stage string)

type MediaProcessor interface {
	CaptureArtwork(context.Context, string, string, PlaybackSource, ProcessingProgress) (string, error)
	CapturePreviewWithProgress(context.Context, string, string, PlaybackSource, ProcessingProgress) (PreviewThumbnails, error)
}

type MediaProcessingRepository interface {
	ClaimMediaProcessing(context.Context, int) ([]MediaProcessingJob, error)
	GetPlaybackSource(context.Context, string, string) (PlaybackSource, error)
	ArtworkPresence(context.Context, string, string) (bool, error)
	UpdateMediaProcessingProgress(context.Context, string, int, string) error
	CompleteMediaProcessing(context.Context, string) error
	FailMediaProcessing(context.Context, string, string) error
	SetArtworkIfMissing(context.Context, string, string, string) (bool, error)
	SavePreviewThumbnails(context.Context, string, string, PreviewThumbnails) error
}

type MediaProcessingWorker struct {
	repository MediaProcessingRepository
	processor  MediaProcessor
}

type MediaProcessingBatchResult struct {
	Attempted int
	Completed int
	Failed    int
}

func NewMediaProcessingWorker(repository MediaProcessingRepository, processor MediaProcessor) MediaProcessingWorker {
	return MediaProcessingWorker{repository: repository, processor: processor}
}

func (worker MediaProcessingWorker) RunBatch(ctx context.Context, limit int) (MediaProcessingBatchResult, error) {
	if limit < 1 {
		limit = 1
	}
	jobs, err := worker.repository.ClaimMediaProcessing(ctx, limit)
	if err != nil {
		return MediaProcessingBatchResult{}, err
	}
	result := MediaProcessingBatchResult{Attempted: len(jobs)}
	for _, job := range jobs {
		if err := worker.run(ctx, job); err != nil {
			slog.Error("media processing job failed", "job_id", job.ID, "job_type", job.JobType, "entity", job.EntityType, "error", err)
			result.Failed++
			if markErr := worker.repository.FailMediaProcessing(ctx, job.ID, processingSafeError(err)); markErr != nil {
				return result, fmt.Errorf("mark media processing failed: %w", markErr)
			}
			continue
		}
		if err := worker.repository.CompleteMediaProcessing(ctx, job.ID); err != nil {
			return result, err
		}
		result.Completed++
	}
	return result, nil
}

func (worker MediaProcessingWorker) run(ctx context.Context, job MediaProcessingJob) error {
	report := func(percent int, stage string) {
		if percent < 0 {
			percent = 0
		} else if percent > 99 {
			percent = 99
		}
		_ = worker.repository.UpdateMediaProcessingProgress(ctx, job.ID, percent, strings.TrimSpace(stage))
	}
	report(2, "PREPARING")
	switch job.JobType {
	case ProcessingJobArtwork:
		hasArtwork, err := worker.repository.ArtworkPresence(ctx, job.EntityType, job.EntityID)
		if err != nil {
			return err
		}
		if hasArtwork {
			report(99, "ARTWORK_PRESERVED")
			break
		}
		source, err := worker.repository.GetPlaybackSource(ctx, job.EntityType, job.EntityID)
		if err != nil {
			return err
		}
		artworkURL, err := worker.processor.CaptureArtwork(ctx, job.EntityType, job.EntityID, source, report)
		if err != nil {
			return err
		}
		if _, err := worker.repository.SetArtworkIfMissing(ctx, job.EntityType, job.EntityID, artworkURL); err != nil {
			return err
		}
	case ProcessingJobScrubPreview:
		source, err := worker.repository.GetPlaybackSource(ctx, job.EntityType, job.EntityID)
		if err != nil {
			return err
		}
		preview, err := worker.processor.CapturePreviewWithProgress(ctx, job.EntityType, job.EntityID, source, report)
		if err != nil {
			return err
		}
		if err := worker.repository.SavePreviewThumbnails(ctx, job.EntityType, job.EntityID, preview); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported media processing job %q", job.JobType)
	}
	report(99, "SAVING")
	return nil
}

func processingSafeError(err error) string {
	if err == nil {
		return "No se pudo preparar la portada o los fotogramas."
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "connection refused"), strings.Contains(msg, "no route to host"), strings.Contains(msg, "network is unreachable"):
		return "Docker no alcanzó la URL del video. Usa una IP de la red o un enlace público, no localhost."
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "deadline"):
		return "La captura tardó demasiado. Prueba un MP4 más corto o un HLS que permita extraer frames."
	case strings.Contains(msg, "incomplete preview"):
		return "Los fotogramas no cubren todo el episodio. Vuelve a pulsar Preparar para TV."
	case strings.Contains(msg, "invalid data"), strings.Contains(msg, "does not contain any stream"), strings.Contains(msg, "capture thumbnail"), strings.Contains(msg, "capture preview"):
		return "No se pudo extraer imagen de esa fuente HLS/MP4."
	default:
		return "No se pudo preparar la portada o los fotogramas."
	}
}
