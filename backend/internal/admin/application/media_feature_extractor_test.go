package application

import "testing"

func TestMediaFeatureSetRequiresBoundedValidWindows(t *testing.T) {
	features := MediaFeatureSet{
		ContentID:       "episode-1",
		DurationMillis:  3_600_000,
		AnalyzerVersion: "v5-test",
		Audio: []AudioFeatureWindow{{
			StartMillis: 183_000, EndMillis: 194_000, MusicProbability: .9,
		}},
	}
	if !features.Valid() {
		t.Fatalf("features=%+v must be valid", features)
	}
	features.Audio[0].EndMillis = 3_600_001
	if features.Valid() {
		t.Fatal("feature windows outside the source duration must be rejected")
	}
}
