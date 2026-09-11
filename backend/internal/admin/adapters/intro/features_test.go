package intro

import (
	"testing"

	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/admin/domain"
)

func TestFeatureSetFromSegmentMapKeepsTimestampedAudioWindows(t *testing.T) {
	features := featureSetFromSegmentMap(application.MediaFeatureRequest{ContentID: "movie-1", AnalyzerVersion: "credits-v5"}, domain.EpisodeSegmentMap{
		DurationSeconds: 90,
		Segments: []domain.EpisodeSegment{
			{StartSeconds: 0, DurationSeconds: 20, Values: []uint32{1, 2}, SecondsPerFingerprint: 10},
			{StartSeconds: 60, DurationSeconds: 20, Values: []uint32{3, 4}, SecondsPerFingerprint: 10},
		},
	})
	if !features.Valid() || len(features.Audio) != 2 {
		t.Fatalf("features=%#v", features)
	}
	if features.Audio[1].StartMillis != 60_000 || features.Audio[1].EndMillis != 80_000 || features.Audio[1].Fingerprint[0] != 3 {
		t.Fatalf("second window=%#v", features.Audio[1])
	}
}
