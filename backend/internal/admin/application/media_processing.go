package application

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

const (
	ProcessingJobArtwork      = "ARTWORK_CAPTURE"
	ProcessingJobScrubPreview = "SCRUB_PREVIEW"
)

type MediaProcessingJob struct {
	InputFormat        string           `json:"input_format,omitempty"`
	PlaybackFormat     string           `json:"playback_format,omitempty"`
	PreparationStatus  string           `json:"preparation_status,omitempty"`
	ID                 string           `json:"id"`
	Kind               ProcessingKind   `json:"kind"`
	EntityType         string           `json:"entity_type"`
	EntityID           string           `json:"entity_id"`
	JobType            string           `json:"job_type"`
	Status             ProcessingStatus `json:"status"`
	ProgressPercent    int              `json:"progress_percent"`
	Stage              string           `json:"stage"`
	Message            string           `json:"message"`
	SafeError          string           `json:"error,omitempty"`
	Attempts           int              `json:"attempts"`
	ClaimToken         string           `json:"-"`
	UnitsCompleted     int64            `json:"units_completed"`
	UnitsTotal         *int64           `json:"units_total"`
	CurrentItem        string           `json:"current_item"`
	CurrentIndex       int              `json:"current_index"`
	TotalItems         int              `json:"total_items"`
	ProcessedSeconds   int64            `json:"processed_seconds"`
	TotalSeconds       *int64           `json:"total_seconds"`
	EstimatedRemaining *int64           `json:"estimated_remaining"`
	RequestedAt        time.Time        `json:"requested_at"`
	StartedAt          *time.Time       `json:"started_at,omitempty"`
	CompletedAt        *time.Time       `json:"completed_at,omitempty"`
	UpdatedAt          time.Time        `json:"updated_at"`
	HeartbeatAt        *time.Time       `json:"heartbeat_at,omitempty"`
	LeaseExpiresAt     *time.Time       `json:"lease_expires_at,omitempty"`
	SourceRevision     string           `json:"source_revision"`
	Checkpoint         json.RawMessage  `json:"checkpoint"`
}

type MediaProcessingQueueResult struct {
	QueuedJobTypes   []string `json:"queued_job_types"`
	ArtworkPreserved bool     `json:"artwork_preserved"`
}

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
	events     *ProcessingEventHub
}

type MediaProcessingBatchResult struct {
	Attempted int
	Completed int
	Failed    int
}

func NewMediaProcessingWorker(repository MediaProcessingRepository, processor MediaProcessor, eventHubs ...*ProcessingEventHub) MediaProcessingWorker {
	var events *ProcessingEventHub
	if len(eventHubs) > 0 {
		events = eventHubs[0]
	}
	return MediaProcessingWorker{repository: repository, processor: processor, events: events}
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
			safeError := processingSafeError(err)
			if markErr := worker.repository.FailMediaProcessing(ctx, job.ID, safeError); markErr != nil {
				return result, fmt.Errorf("mark media processing failed: %w", markErr)
			}
			job.SafeError = safeError
			worker.publish(job, ProgressUpdate{Stage: ProcessingStageFailed, Message: safeError}, ProcessingEventFailed, ProcessingStatusFailed)
			continue
		}
		if err := worker.repository.CompleteMediaProcessing(ctx, job.ID); err != nil {
			return result, err
		}
		worker.publish(job, ProgressUpdate{Percent: 100, Stage: ProcessingStageCompleted}, ProcessingEventCompleted, ProcessingStatusCompleted)
		result.Completed++
	}
	return result, nil
}

func (worker MediaProcessingWorker) run(ctx context.Context, job MediaProcessingJob) error {
	previous := ProgressUpdate{Percent: job.ProgressPercent}
	report := func(update ProgressUpdate) error {
		update.Stage = strings.TrimSpace(update.Stage)
		update = NormalizeProgress(previous, update)
		if err := worker.repository.UpdateMediaProcessingProgress(ctx, job.ID, update.Percent, update.Stage); err != nil {
			return err
		}
		worker.publish(job, update, ProcessingEventUpdated, ProcessingStatusRunning)
		previous = update
		return nil
	}
	if err := report(ProgressUpdate{Percent: 2, Stage: ProcessingStageProbingSource}); err != nil {
		return err
	}
	switch job.JobType {
	case ProcessingJobArtwork:
		hasArtwork, err := worker.repository.ArtworkPresence(ctx, job.EntityType, job.EntityID)
		if err != nil {
			return err
		}
		if hasArtwork {
			if err := report(ProgressUpdate{Percent: 99, Stage: ProcessingStageSaving, Message: "La portada existente se conservó."}); err != nil {
				return err
			}
			break
		}
		source, err := worker.repository.GetPlaybackSource(ctx, job.EntityType, job.EntityID)
		if err != nil {
			return err
		}
		if err := report(ProgressUpdate{Percent: 10, Stage: ProcessingStageCapturingArtwork}); err != nil {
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
		if err := report(ProgressUpdate{Percent: 10, Stage: ProcessingStageGeneratingPreviews}); err != nil {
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
	return report(ProgressUpdate{Percent: 99, Stage: ProcessingStageSaving})
}

func (worker MediaProcessingWorker) publish(job MediaProcessingJob, update ProgressUpdate, eventType ProcessingEventType, status ProcessingStatus) {
	if worker.events == nil {
		return
	}
	kind := job.Kind
	if kind == "" {
		kind = ProcessingKindMedia
	}
	message := update.Message
	if message == "" {
		message = job.Message
	}
	worker.events.Publish(ProcessingEvent{
		Type: eventType,
		Item: ProcessingItem{
			ID:                 job.ID,
			Kind:               kind,
			JobType:            job.JobType,
			Status:             status,
			Stage:              update.Stage,
			Message:            message,
			EntityType:         job.EntityType,
			EntityID:           job.EntityID,
			ProgressPercent:    update.Percent,
			UnitsCompleted:     update.UnitsCompleted,
			UnitsTotal:         update.UnitsTotal,
			CurrentItem:        update.CurrentItem,
			CurrentIndex:       update.CurrentIndex,
			TotalItems:         update.TotalItems,
			ProcessedSeconds:   update.ProcessedSeconds,
			TotalSeconds:       update.TotalSeconds,
			EstimatedRemaining: update.EstimatedRemaining,
			RequestedAt:        job.RequestedAt,
			StartedAt:          job.StartedAt,
			UpdatedAt:          job.UpdatedAt,
			CompletedAt:        job.CompletedAt,
			HeartbeatAt:        job.HeartbeatAt,
			LeaseExpiresAt:     job.LeaseExpiresAt,
			Retryable:          status == ProcessingStatusFailed,
			SafeError:          job.SafeError,
		},
	})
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
