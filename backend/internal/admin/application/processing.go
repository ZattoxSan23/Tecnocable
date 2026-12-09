package application

import "time"

type ProcessingKind string

const (
	ProcessingKindMedia         ProcessingKind = "MEDIA"
	ProcessingKindIntroAnalysis ProcessingKind = "INTRO_ANALYSIS"
)

type ProcessingStatus string

const (
	ProcessingStatusPending   ProcessingStatus = "PENDING"
	ProcessingStatusRunning   ProcessingStatus = "RUNNING"
	ProcessingStatusCompleted ProcessingStatus = "COMPLETED"
	ProcessingStatusFailed    ProcessingStatus = "FAILED"
)

type ProcessingStage = string

const (
	ProcessingStageQueued              = "QUEUED"
	ProcessingStageProbingSource       = "PROBING_SOURCE"
	ProcessingStageCapturingArtwork    = "CAPTURING_ARTWORK"
	ProcessingStageGeneratingPreviews  = "GENERATING_PREVIEWS"
	ProcessingStageComposingSprites    = "COMPOSING_SPRITES"
	ProcessingStageUploadingSprites    = "UPLOADING_SPRITES"
	ProcessingStageUploadingManifest   = "UPLOADING_MANIFEST"
	ProcessingStageSaving              = "SAVING"
	ProcessingStageLoadingEpisodes     = "LOADING_EPISODES"
	ProcessingStageExtractingHeadAudio = "EXTRACTING_HEAD_AUDIO"
	ProcessingStageExtractingTailAudio = "EXTRACTING_TAIL_AUDIO"
	ProcessingStageAnalyzingEpisode    = "ANALYZING_EPISODE"
	ProcessingStageComparingEpisodes   = "COMPARING_EPISODES"
	ProcessingStageApplyingResults     = "APPLYING_RESULTS"
	ProcessingStageCompleted           = "COMPLETED"
	ProcessingStagePartial             = "PARTIAL"
	ProcessingStageFailed              = "FAILED"
)

type ProgressUpdate struct {
	Percent            int
	Stage              string
	Message            string
	UnitsCompleted     int64
	UnitsTotal         *int64
	CurrentItem        string
	CurrentIndex       int
	TotalItems         int
	ProcessedSeconds   int64
	TotalSeconds       *int64
	EstimatedRemaining *int64
}

type ProcessingProgress func(ProgressUpdate) error

// NormalizeProgress keeps an in-flight update safe to persist and publish.
// Completion is persisted separately, so progress reports never reach 100.
func NormalizeProgress(previous ProgressUpdate, update ProgressUpdate) ProgressUpdate {
	if update.Percent < 0 {
		update.Percent = 0
	}
	if update.Percent > 99 {
		update.Percent = 99
	}
	if update.Percent < previous.Percent {
		update.Percent = previous.Percent
	}

	if update.UnitsCompleted < 0 {
		update.UnitsCompleted = 0
	}
	update.UnitsTotal = normalizeOptionalNonNegative(update.UnitsTotal)
	if update.UnitsTotal != nil && update.UnitsCompleted > *update.UnitsTotal {
		update.UnitsTotal = nil
	}

	if update.CurrentIndex < 0 {
		update.CurrentIndex = 0
	}
	if update.TotalItems < 0 {
		update.TotalItems = 0
	}
	if update.ProcessedSeconds < 0 {
		update.ProcessedSeconds = 0
	}
	update.TotalSeconds = normalizeOptionalNonNegative(update.TotalSeconds)
	if update.TotalSeconds != nil && update.ProcessedSeconds > *update.TotalSeconds {
		update.TotalSeconds = nil
	}
	update.EstimatedRemaining = normalizeOptionalNonNegative(update.EstimatedRemaining)

	return update
}

func normalizeOptionalNonNegative(value *int64) *int64 {
	if value == nil || *value < 0 {
		return nil
	}
	return value
}

type ProcessingItem struct {
	ID                 string           `json:"id"`
	Kind               ProcessingKind   `json:"kind"`
	JobType            string           `json:"job_type"`
	Status             ProcessingStatus `json:"status"`
	Stage              string           `json:"stage"`
	Message            string           `json:"message"`
	EntityType         string           `json:"entity_type"`
	EntityID           string           `json:"entity_id"`
	SeasonID           string           `json:"season_id"`
	EpisodeID          string           `json:"episode_id"`
	Title              string           `json:"title"`
	ProgressPercent    int              `json:"progress_percent"`
	UnitsCompleted     int64            `json:"units_completed"`
	UnitsTotal         *int64           `json:"units_total"`
	CurrentItem        string           `json:"current_item"`
	CurrentIndex       int              `json:"current_index"`
	TotalItems         int              `json:"total_items"`
	ProcessedSeconds   int64            `json:"processed_seconds"`
	TotalSeconds       *int64           `json:"total_seconds"`
	EstimatedRemaining *int64           `json:"estimated_remaining"`
	QueuePosition      *int             `json:"queue_position"`
	RequestedAt        time.Time        `json:"requested_at"`
	StartedAt          *time.Time       `json:"started_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
	CompletedAt        *time.Time       `json:"completed_at"`
	HeartbeatAt        *time.Time       `json:"heartbeat_at"`
	LeaseExpiresAt     *time.Time       `json:"lease_expires_at"`
	Retryable          bool             `json:"retryable"`
	SafeError          string           `json:"safe_error"`
}

type ProcessingSummary struct {
	Active              []ProcessingItem `json:"active"`
	Recent              []ProcessingItem `json:"recent"`
	QueuedCount         int              `json:"queued_count"`
	RunningCount        int              `json:"running_count"`
	FailedCount         int              `json:"failed_count"`
	LastWorkerHeartbeat *time.Time       `json:"last_worker_heartbeat"`
	WorkerAvailable     bool             `json:"worker_available"`
}
