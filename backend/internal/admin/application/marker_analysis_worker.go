package application

import (
	"context"
	"errors"
	"fmt"

	"tecnocable-go/backend/internal/admin/domain"
)

var ErrNoMarkerAnalysisJob = errors.New("no marker analysis job")

// MarkerAnalysisJob is a leased unit of V5 work. RunID prevents a slow,
// superseded analyzer from publishing state after an administrator requeues it.
type MarkerAnalysisJob struct {
	ID                string
	RunID             string
	EntityType        string
	EntityID          string
	Source            PlaybackSource
	SourceFingerprint string
	AnalyzerVersion   string
}

func (job MarkerAnalysisJob) Valid() bool {
	return job.ID != "" && job.RunID != "" && (job.EntityType == "MOVIE" || job.EntityType == "EPISODE") && job.EntityID != "" && job.Source.URL != ""
}

type MarkerAnalysisRepository interface {
	ClaimMarkerAnalysisJob(context.Context) (MarkerAnalysisJob, error)
	StoreMediaFeatures(context.Context, MarkerAnalysisJob, MediaFeatureSet) error
	StoreMarkerCertification(context.Context, MarkerAnalysisJob, domain.MarkerCertificationEvidence, domain.MarkerCertification) error
	UpdateMarkerAnalysisProgress(context.Context, MarkerAnalysisJob, MarkerAnalysisProgress) error
	CompleteMarkerAnalysis(context.Context, MarkerAnalysisJob) error
	FailMarkerAnalysis(context.Context, MarkerAnalysisJob, error) error
}

type MarkerCandidateDetector interface {
	Detect(context.Context, MarkerAnalysisJob, MediaFeatureSet, func(MarkerAnalysisProgress)) ([]domain.MarkerCertificationEvidence, error)
}

type MarkerAnalysisWorker struct {
	repository MarkerAnalysisRepository
	extractor  MediaFeatureExtractor
	detector   MarkerCandidateDetector
}

type MarkerAnalysisResult struct {
	Processed      bool
	JobID          string
	EntityType     string
	EntityID       string
	Certifications int
}

func NewMarkerAnalysisWorker(repository MarkerAnalysisRepository, extractor MediaFeatureExtractor, detector MarkerCandidateDetector) *MarkerAnalysisWorker {
	return &MarkerAnalysisWorker{repository: repository, extractor: extractor, detector: detector}
}

func (worker *MarkerAnalysisWorker) RunOnce(ctx context.Context) (MarkerAnalysisResult, error) {
	job, err := worker.repository.ClaimMarkerAnalysisJob(ctx)
	if errors.Is(err, ErrNoMarkerAnalysisJob) {
		return MarkerAnalysisResult{}, nil
	}
	if err != nil {
		return MarkerAnalysisResult{}, err
	}
	result := MarkerAnalysisResult{Processed: true, JobID: job.ID, EntityType: job.EntityType, EntityID: job.EntityID}
	if !job.Valid() || worker.extractor == nil || worker.detector == nil {
		return result, worker.fail(ctx, job, errors.New("invalid marker analysis job or dependencies"))
	}
	if err := worker.update(ctx, job, "PROBING", 5, "Comprobando la fuente antes de analizarla."); err != nil {
		return result, worker.fail(ctx, job, err)
	}
	features, err := worker.extractor.ExtractFeatures(ctx, MediaFeatureRequest{
		ContentID:         job.EntityID,
		ContentType:       job.EntityType,
		Source:            job.Source,
		SourceFingerprint: job.SourceFingerprint,
		AnalyzerVersion:   analyzerVersion(job),
	}, func(progress MediaFeatureProgress) {
		percent := 10
		if progress.UnitsTotal > 0 {
			percent += min(45, max(0, 45*progress.UnitsCompleted/progress.UnitsTotal))
		}
		message := "Extrayendo señales de audio, imagen y texto."
		if progress.Stage != "" {
			message = "Extrayendo " + progress.Stage + " para el análisis audiovisual."
		}
		_ = worker.update(ctx, job, "EXTRACTING_FEATURES", percent, message)
	})
	if err != nil {
		return result, worker.fail(ctx, job, fmt.Errorf("extract media features: %w", err))
	}
	if !features.Valid() || features.ContentID != job.EntityID {
		return result, worker.fail(ctx, job, errors.New("feature extractor returned invalid media features"))
	}
	if err := worker.repository.StoreMediaFeatures(ctx, job, features); err != nil {
		return result, worker.fail(ctx, job, fmt.Errorf("store media features: %w", err))
	}
	if err := worker.update(ctx, job, "DETECTING", 60, "Generando candidatos independientes de intro y créditos."); err != nil {
		return result, worker.fail(ctx, job, err)
	}
	evidence, err := worker.detector.Detect(ctx, job, features, func(progress MarkerAnalysisProgress) {
		stage := progress.Stage
		if stage == "" {
			stage = "VERIFYING"
		}
		percent := progress.ProgressPercent
		if percent < 60 || percent > 97 {
			percent = 75
		}
		_ = worker.update(ctx, job, stage, percent, progress.Message)
	})
	if err != nil {
		return result, worker.fail(ctx, job, fmt.Errorf("detect marker candidates: %w", err))
	}
	if err := worker.update(ctx, job, "CERTIFYING", 98, "Verificando la evidencia antes de permitirla en TV."); err != nil {
		return result, worker.fail(ctx, job, err)
	}
	for _, item := range evidence {
		certification := domain.CertifyMarker(item)
		if err := worker.repository.StoreMarkerCertification(ctx, job, item, certification); err != nil {
			return result, worker.fail(ctx, job, fmt.Errorf("store marker certification: %w", err))
		}
		result.Certifications++
	}
	message := "No se certificó ningún marcador; la TV conservará un comportamiento seguro."
	for _, item := range evidence {
		if domain.CertifyMarker(item).PlaybackEligible() {
			message = "Marcadores certificados automáticamente y listos para TV."
			break
		}
	}
	if err := worker.update(ctx, job, "COMPLETED", 100, message); err != nil {
		return result, worker.fail(ctx, job, err)
	}
	if err := worker.repository.CompleteMarkerAnalysis(ctx, job); err != nil {
		return result, worker.fail(ctx, job, fmt.Errorf("complete marker analysis: %w", err))
	}
	return result, nil
}

func (worker *MarkerAnalysisWorker) update(ctx context.Context, job MarkerAnalysisJob, stage string, percent int, message string) error {
	return worker.repository.UpdateMarkerAnalysisProgress(ctx, job, MarkerAnalysisProgress{
		Status: "RUNNING", Stage: stage, ProgressPercent: percent, RunID: job.RunID, Message: message,
	})
}

func (worker *MarkerAnalysisWorker) fail(ctx context.Context, job MarkerAnalysisJob, err error) error {
	_ = worker.repository.FailMarkerAnalysis(ctx, job, err)
	_ = worker.repository.UpdateMarkerAnalysisProgress(ctx, job, MarkerAnalysisProgress{
		Status: "FAILED", Stage: "FAILED", RunID: job.RunID,
		Message: "El análisis no pudo terminar; corrige la fuente y vuelve a intentarlo.", SafeError: "ANALYSIS_FAILED",
	})
	return err
}

func analyzerVersion(job MarkerAnalysisJob) string {
	if job.AnalyzerVersion != "" {
		return job.AnalyzerVersion
	}
	return "credits-v5"
}
