package application

import (
	"context"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
)

func TestLegacyMarkerDetectorTurnsSeasonConsensusIntoReviewableV5Evidence(t *testing.T) {
	detector := ExistingEvidenceDetector{Lookup: legacyEvidenceLookupStub{items: []domain.SegmentEvidence{{
		EpisodeID: "episode-1", AlgorithmVersion: "intro-v4-season-consensus", Kind: domain.DetectionCredits,
		Scope: domain.DetectionScopeSeasonConsensus, StartSeconds: 2_400, EndSeconds: 2_460,
		AudioScore: .92, VisualScore: .93, Confidence: .91, SupportCount: 3, ComparedCount: 3,
	}}}}
	evidence, err := detector.Detect(context.Background(), MarkerAnalysisJob{EntityType: "EPISODE", EntityID: "episode-1"}, MediaFeatureSet{}, nil)
	if err != nil || len(evidence) != 1 {
		t.Fatalf("Detect()=%#v,%v", evidence, err)
	}
	item := evidence[0]
	if item.ContentType != domain.MarkerContentSeries || item.StartMillis != 2_400_000 || !item.CrossEpisodeVerified || item.CrossEpisodeScore != 1 {
		t.Fatalf("evidence=%#v", item)
	}
	if certification := domain.CertifyMarker(item); certification.Status != domain.CertificationAutoReview {
		t.Fatalf("legacy evidence must stay review-only, got=%#v", certification)
	}
}

type legacyEvidenceLookupStub struct{ items []domain.SegmentEvidence }

func (stub legacyEvidenceLookupStub) ListLegacyMarkerEvidence(context.Context, MarkerAnalysisJob) ([]domain.SegmentEvidence, error) {
	return stub.items, nil
}
