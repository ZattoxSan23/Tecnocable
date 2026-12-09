package application

import (
	"context"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
)

func TestMarkerAnalysisWorkerPersistsFeaturesAndKeepsUncertainMarkerOutOfPlayback(t *testing.T) {
	repository := &markerAnalysisRepositoryStub{job: MarkerAnalysisJob{
		ID: "job-1", RunID: "run-1", EntityType: "MOVIE", EntityID: "movie-1", SourceFingerprint: "sha256:source",
		Source: PlaybackSource{ID: "source-1", URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true},
	}}
	extractor := markerFeatureExtractorStub{features: MediaFeatureSet{ContentID: "movie-1", DurationMillis: 120_000, AnalyzerVersion: "credits-v5"}}
	detector := markerDetectorStub{evidence: []domain.MarkerCertificationEvidence{{
		ContentType: domain.MarkerContentMovie, Kind: domain.DetectionCredits, StartMillis: 100_000,
		ExistenceConfidence: .9999, BoundaryConfidence: .99, StrongIndependentSignals: 3,
		IndependentVerifier: domain.VerificationPass, NarrativeEnd: domain.VerificationPass, PostCreditsScan: domain.VerificationPass,
	}}}
	worker := NewMarkerAnalysisWorker(repository, extractor, detector)

	result, err := worker.RunOnce(context.Background())
	if err != nil || !result.Processed || result.Certifications != 1 {
		t.Fatalf("RunOnce()=%#v,%v", result, err)
	}
	if repository.features.ContentID != "movie-1" {
		t.Fatalf("stored features=%#v", repository.features)
	}
	if len(repository.certifications) != 1 || repository.certifications[0].Status != domain.CertificationAutoReview || repository.certifications[0].PlaybackEligible() {
		t.Fatalf("certifications=%#v", repository.certifications)
	}
	if !repository.completed || !containsMarkerStage(repository.progress, "EXTRACTING_FEATURES") || !containsMarkerStage(repository.progress, "CERTIFYING") {
		t.Fatalf("completion=%v progress=%#v", repository.completed, repository.progress)
	}
}

func TestMarkerAnalysisWorkerHasNoWorkWhenQueueIsEmpty(t *testing.T) {
	worker := NewMarkerAnalysisWorker(&markerAnalysisRepositoryStub{claimErr: ErrNoMarkerAnalysisJob}, markerFeatureExtractorStub{}, markerDetectorStub{})
	result, err := worker.RunOnce(context.Background())
	if err != nil || result.Processed {
		t.Fatalf("RunOnce()=%#v,%v", result, err)
	}
}

type markerAnalysisRepositoryStub struct {
	job            MarkerAnalysisJob
	claimErr       error
	features       MediaFeatureSet
	certifications []domain.MarkerCertification
	progress       []MarkerAnalysisProgress
	completed      bool
}

func (stub *markerAnalysisRepositoryStub) ClaimMarkerAnalysisJob(context.Context) (MarkerAnalysisJob, error) {
	if stub.claimErr != nil {
		return MarkerAnalysisJob{}, stub.claimErr
	}
	return stub.job, nil
}
func (stub *markerAnalysisRepositoryStub) StoreMediaFeatures(_ context.Context, _ MarkerAnalysisJob, features MediaFeatureSet) error {
	stub.features = features
	return nil
}
func (stub *markerAnalysisRepositoryStub) StoreMarkerCertification(_ context.Context, _ MarkerAnalysisJob, _ domain.MarkerCertificationEvidence, certification domain.MarkerCertification) error {
	stub.certifications = append(stub.certifications, certification)
	return nil
}
func (stub *markerAnalysisRepositoryStub) UpdateMarkerAnalysisProgress(_ context.Context, _ MarkerAnalysisJob, progress MarkerAnalysisProgress) error {
	stub.progress = append(stub.progress, progress)
	return nil
}
func (stub *markerAnalysisRepositoryStub) CompleteMarkerAnalysis(context.Context, MarkerAnalysisJob) error {
	stub.completed = true
	return nil
}
func (stub *markerAnalysisRepositoryStub) FailMarkerAnalysis(context.Context, MarkerAnalysisJob, error) error {
	return nil
}

type markerFeatureExtractorStub struct {
	features MediaFeatureSet
	err      error
}

func (stub markerFeatureExtractorStub) ExtractFeatures(_ context.Context, _ MediaFeatureRequest, progress func(MediaFeatureProgress)) (MediaFeatureSet, error) {
	if progress != nil {
		progress(MediaFeatureProgress{Stage: "AUDIO", UnitsCompleted: 1, UnitsTotal: 2})
	}
	return stub.features, stub.err
}

type markerDetectorStub struct {
	evidence []domain.MarkerCertificationEvidence
	err      error
}

func (stub markerDetectorStub) Detect(context.Context, MarkerAnalysisJob, MediaFeatureSet, func(MarkerAnalysisProgress)) ([]domain.MarkerCertificationEvidence, error) {
	return stub.evidence, stub.err
}

func containsMarkerStage(items []MarkerAnalysisProgress, stage string) bool {
	for _, item := range items {
		if item.Stage == stage {
			return true
		}
	}
	return false
}
