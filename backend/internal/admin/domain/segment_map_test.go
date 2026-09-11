package domain

import "testing"

func TestDiscoverRepeatedSegmentsFindsLateThemeAtDifferentOffsets(t *testing.T) {
	common := sequenceForSegmentMap(50_000, 36)
	candidates := DiscoverRepeatedSegments([]EpisodeSegmentMap{
		{EpisodeID: "e1", Segments: []EpisodeSegment{{StartSeconds: 8*60 + 20, Values: append(sequenceForSegmentMap(1, 8), common...), SecondsPerFingerprint: 1}}},
		{EpisodeID: "e2", Segments: []EpisodeSegment{{StartSeconds: 5*60 + 10, Values: append(sequenceForSegmentMap(2, 14), common...), SecondsPerFingerprint: 1}}},
		{EpisodeID: "e3", Segments: []EpisodeSegment{{StartSeconds: 9*60 + 40, Values: append(sequenceForSegmentMap(3, 20), common...), SecondsPerFingerprint: 1}}},
	}, DetectionIntro, DetectionPolicy{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0})
	if len(candidates) == 0 {
		t.Fatal("no candidate found")
	}
	starts := map[string]int64{}
	for _, episodeRange := range candidates[0].Ranges {
		starts[episodeRange.EpisodeID] = episodeRange.StartSeconds
	}
	if starts["e1"] != 8*60+28 || starts["e2"] != 5*60+24 || starts["e3"] != 9*60+60 {
		t.Fatalf("candidate ranges=%+v", candidates[0].Ranges)
	}
}

func TestDiscoverRepeatedSegmentsUsesRealSecondsForDenseFingerprints(t *testing.T) {
	common := duplicatedFingerprintValues(sequenceForSegmentMap(90_000, 20))
	candidates := DiscoverRepeatedSegments([]EpisodeSegmentMap{
		{EpisodeID: "e1", Segments: []EpisodeSegment{{StartSeconds: 100, Values: append(duplicatedFingerprintValues(sequenceForSegmentMap(1, 4)), common...), SecondsPerFingerprint: .5}}},
		{EpisodeID: "e2", Segments: []EpisodeSegment{{StartSeconds: 200, Values: append(duplicatedFingerprintValues(sequenceForSegmentMap(2, 6)), common...), SecondsPerFingerprint: .5}}},
	}, DetectionIntro, DetectionPolicy{MinimumDurationSeconds: 8, MaximumDurationSeconds: 60, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0})
	if len(candidates) == 0 {
		t.Fatal("no candidate found")
	}
	starts := map[string]int64{}
	for _, episodeRange := range candidates[0].Ranges {
		starts[episodeRange.EpisodeID] = episodeRange.StartSeconds
	}
	if starts["e1"] != 104 || starts["e2"] != 206 {
		t.Fatalf("timestamps are not seconds: %+v", candidates[0].Ranges)
	}
}

func TestDiscoverRepeatedSegmentsJoinsContiguousWindowsBeforeMatching(t *testing.T) {
	common := sequenceForSegmentMap(120_000, 20)
	candidates := DiscoverRepeatedSegments([]EpisodeSegmentMap{
		{EpisodeID: "e1", Segments: []EpisodeSegment{
			{StartSeconds: 120, DurationSeconds: 10, Values: common[:10], SecondsPerFingerprint: 1, Zone: AnalysisZoneOpening},
			{StartSeconds: 130, DurationSeconds: 10, Values: common[10:], SecondsPerFingerprint: 1, Zone: AnalysisZoneOpening},
		}},
		{EpisodeID: "e2", Segments: []EpisodeSegment{
			{StartSeconds: 210, DurationSeconds: 10, Values: common[:10], SecondsPerFingerprint: 1, Zone: AnalysisZoneOpening},
			{StartSeconds: 220, DurationSeconds: 10, Values: common[10:], SecondsPerFingerprint: 1, Zone: AnalysisZoneOpening},
		}},
	}, DetectionIntro, DetectionPolicy{MinimumDurationSeconds: 16, MaximumDurationSeconds: 60, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0})
	if len(candidates) == 0 {
		t.Fatal("contiguous audio windows must be combined before matching")
	}
	if candidates[0].Ranges[0].EndSeconds-candidates[0].Ranges[0].StartSeconds < 20 {
		t.Fatalf("combined candidate too short: %+v", candidates[0].Ranges)
	}
}

func TestBuildAnalysisWindowsSamplesMinuteEightInHourEpisode(t *testing.T) {
	windows := BuildAnalysisWindows(60*60, AnalysisProfile{
		ScanStrideSeconds:   45,
		DenseOpeningSeconds: 720,
		DenseEndingSeconds:  720,
		SampleSeconds:       24,
		MaximumWindows:      160,
	})
	if !windowContains(windows, 8*60) {
		t.Fatalf("windows do not cover minute eight: %#v", windows)
	}
	if len(windows) > 160 {
		t.Fatalf("windows=%d, want <=160", len(windows))
	}
}

func TestBuildAnalysisWindowsAvoidsDuplicateOffsetsAndRespectsBudget(t *testing.T) {
	windows := BuildAnalysisWindows(90*60, AnalysisProfile{
		ScanStrideSeconds:   45,
		DenseOpeningSeconds: 720,
		DenseEndingSeconds:  720,
		SampleSeconds:       24,
		MaximumWindows:      160,
	})
	seen := map[int64]bool{}
	for _, window := range windows {
		if seen[window.StartSeconds] {
			t.Fatalf("duplicate window at %d", window.StartSeconds)
		}
		seen[window.StartSeconds] = true
	}
	if len(windows) > 160 {
		t.Fatalf("windows=%d, want <=160", len(windows))
	}
}

func TestBuildAnalysisWindowsCoversShortEpisodeWithoutGaps(t *testing.T) {
	windows := BuildAnalysisWindows(22*60, AnalysisProfile{
		ScanStrideSeconds:   45,
		DenseOpeningSeconds: 720,
		DenseEndingSeconds:  720,
		SampleSeconds:       24,
		MaximumWindows:      160,
	})
	if !windowContains(windows, 0) || !windowContains(windows, 11*60) || !windowContains(windows, 21*60) {
		t.Fatalf("short episode has uncovered area: %#v", windows)
	}
}

func windowContains(windows []AnalysisWindow, second int64) bool {
	for _, window := range windows {
		if window.StartSeconds <= second && second < window.StartSeconds+window.DurationSeconds {
			return true
		}
	}
	return false
}

func sequenceForSegmentMap(start uint32, count int) []uint32 {
	values := make([]uint32, count)
	for index := range values {
		values[index] = start + uint32(index*7919)
	}
	return values
}

func duplicatedFingerprintValues(values []uint32) []uint32 {
	result := make([]uint32, 0, len(values)*2)
	for _, value := range values {
		result = append(result, value, value)
	}
	return result
}
