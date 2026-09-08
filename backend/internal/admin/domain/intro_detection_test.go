package domain

import "testing"

func TestDetectSeasonIntrosFindsSharedAudioAtDifferentOffsets(t *testing.T) {
	common := sequence(10_000, 36)
	episodes := []EpisodeFingerprint{
		{EpisodeID: "e1", SecondsPerFingerprint: 1, Values: append(append(sequence(100, 12), common...), sequence(200, 20)...)},
		{EpisodeID: "e2", SecondsPerFingerprint: 1, Values: append(append(sequence(300, 28), common...), sequence(400, 20)...)},
		{EpisodeID: "e3", SecondsPerFingerprint: 1, Values: append(append(sequence(500, 5), common...), sequence(600, 20)...)},
	}

	result := DetectSeasonIntros(episodes, IntroDetectionOptions{
		MinimumDurationSeconds: 20,
		MaximumDurationSeconds: 120,
		MinimumEpisodeCoverage: 0.66,
		MaximumBitDifference:   0,
	})

	assertIntro(t, result, "e1", 12, 48)
	assertIntro(t, result, "e2", 28, 64)
	assertIntro(t, result, "e3", 5, 41)
}

func TestDetectSeasonIntrosRejectsShortCoincidence(t *testing.T) {
	common := sequence(10_000, 8)
	episodes := []EpisodeFingerprint{
		{EpisodeID: "e1", SecondsPerFingerprint: 1, Values: append(sequence(100, 10), common...)},
		{EpisodeID: "e2", SecondsPerFingerprint: 1, Values: append(sequence(200, 20), common...)},
	}

	result := DetectSeasonIntros(episodes, IntroDetectionOptions{
		MinimumDurationSeconds: 20,
		MaximumDurationSeconds: 120,
		MinimumEpisodeCoverage: 1,
		MaximumBitDifference:   0,
	})

	if len(result) != 0 {
		t.Fatalf("DetectSeasonIntros()=%#v, want no detection", result)
	}
}

func TestDetectSeasonIntrosToleratesSubSecondFingerprintPhaseShift(t *testing.T) {
	common := sequence(10_000, 20)
	episodeOne := repeatFingerprintFrames(common, 8)
	episodeTwo := append([]uint32{999}, repeatFingerprintFrames(common, 8)...)

	result := DetectSeasonIntros([]EpisodeFingerprint{
		{EpisodeID: "e1", SecondsPerFingerprint: 0.125, Values: episodeOne},
		{EpisodeID: "e2", SecondsPerFingerprint: 0.125, Values: episodeTwo},
	}, IntroDetectionOptions{
		MinimumDurationSeconds: 20,
		MaximumDurationSeconds: 60,
		MinimumEpisodeCoverage: 1,
		MaximumBitDifference:   0,
	})

	assertIntro(t, result, "e1", 0, 20)
	assertIntro(t, result, "e2", 0, 20)
}

func TestDetectSeasonIntrosSearchesBeyondMaximumIntroDurationAndCapsResult(t *testing.T) {
	common := sequence(10_000, 200)
	episodes := []EpisodeFingerprint{
		{EpisodeID: "e1", SecondsPerFingerprint: 1, Values: append(sequence(100, 50), common...)},
		{EpisodeID: "e2", SecondsPerFingerprint: 1, Values: append(sequence(200, 70), common...)},
	}
	result := DetectSeasonIntros(episodes, IntroDetectionOptions{
		MinimumDurationSeconds: 20,
		MaximumDurationSeconds: 60,
		SearchWindowSeconds:    300,
		MinimumEpisodeCoverage: 1,
	})
	assertIntro(t, result, "e1", 50, 110)
	assertIntro(t, result, "e2", 70, 130)
}

func sequence(start uint32, count int) []uint32 {
	values := make([]uint32, count)
	for index := range values {
		values[index] = start + uint32(index*7919)
	}
	return values
}

func repeatFingerprintFrames(values []uint32, count int) []uint32 {
	result := make([]uint32, 0, len(values)*count)
	for _, value := range values {
		for range count {
			result = append(result, value)
		}
	}
	return result
}

func assertIntro(t *testing.T, detections []IntroDetection, episodeID string, start, end int64) {
	t.Helper()
	for _, detection := range detections {
		if detection.EpisodeID == episodeID {
			if detection.StartSeconds != start || detection.EndSeconds != end || detection.Confidence < 0.9 {
				t.Fatalf("detection[%s]=%#v, want %d..%d with high confidence", episodeID, detection, start, end)
			}
			return
		}
	}
	t.Fatalf("missing detection for %s in %#v", episodeID, detections)
}

func TestDetectSeasonIntrosAlsoFindsCreditsAtEndOfEpisodes(t *testing.T) {
	commonIntro := sequence(10_000, 36)
	commonCredits := sequence(20_000, 36)
	episodes := []EpisodeFingerprint{
		{EpisodeID: "e1", SecondsPerFingerprint: 1, Values: append(append(sequence(100, 12), commonIntro...), append(sequence(500, 100), commonCredits...)...)},
		{EpisodeID: "e2", SecondsPerFingerprint: 1, Values: append(append(sequence(300, 28), commonIntro...), append(sequence(700, 80), commonCredits...)...)},
	}

	result := DetectSeasonIntros(episodes, IntroDetectionOptions{
		MinimumDurationSeconds: 20,
		MaximumDurationSeconds: 120,
		MinimumEpisodeCoverage: 0.66,
		MaximumBitDifference:   0,
	})

	assertIntro(t, result, "e1", 12, 48) // intro
	assertIntro(t, result, "e2", 28, 64) // intro

	credits := DetectSeasonCredits(episodes, IntroDetectionOptions{
		MinimumDurationSeconds: 20,
		MaximumDurationSeconds: 120,
		MinimumEpisodeCoverage: 0.66,
		MaximumBitDifference:   0,
	})
	if len(credits) < 2 {
		t.Fatalf("DetectSeasonCredits()=%#v, want credits for both episodes", credits)
	}
	for _, detection := range credits {
		total := int64(len(episodes[0].Values))
		if detection.EpisodeID == "e2" {
			total = int64(len(episodes[1].Values))
		}
		if !detection.IsCredits || detection.StartSeconds < total/2 || detection.StartSeconds >= total {
			t.Fatalf("credits[%s]=%#v, want start in the second half of %d", detection.EpisodeID, detection, total)
		}
	}
}
