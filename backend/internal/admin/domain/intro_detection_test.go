package domain

import "testing"

func TestDecideDetectionRequiresThreeEpisodesForAutoApply(t *testing.T) {
	decision := DecideDetection(SegmentEvidence{
		Kind:          DetectionIntro,
		AudioScore:    .995,
		VisualScore:   .95,
		CoverageScore: 1,
		PositionScore: 1,
		Confidence:    .995,
	}, 2)
	if decision != DecisionReview {
		t.Fatalf("decision=%s, want %s", decision, DecisionReview)
	}
}

func TestLongestFingerprintMatchToleratesBriefCompressionNoise(t *testing.T) {
	reference := make([]uint32, 12)
	target := make([]uint32, 12)
	target[5] = 0xFFF // one noisy second differs in 12 bits

	match := longestFingerprintMatch(reference, target, 4)

	if match.length != 12 || match.referenceStart != 0 || match.targetStart != 0 {
		t.Fatalf("match=%+v, want a complete tolerant match", match)
	}
	if match.quality <= .95 || match.quality >= 1 {
		t.Fatalf("quality=%f, want averaged quality that reflects the noisy second", match.quality)
	}
}

func TestDecideDetectionAutoAppliesOnlyStrongSeasonalEvidence(t *testing.T) {
	decision := DecideDetection(SegmentEvidence{
		Kind:          DetectionIntro,
		AudioScore:    .99,
		VisualScore:   .92,
		CoverageScore: .80,
		PositionScore: .95,
		Confidence:    .99,
	}, 3)
	if decision != DecisionAutoApply {
		t.Fatalf("decision=%s, want %s", decision, DecisionAutoApply)
	}
}

func TestDecideDetectionRejectsWeakEvidence(t *testing.T) {
	decision := DecideDetection(SegmentEvidence{
		Kind:          DetectionCredits,
		AudioScore:    .70,
		CoverageScore: .60,
		PositionScore: .90,
		Confidence:    .74,
	}, 8)
	if decision != DecisionNotFound {
		t.Fatalf("decision=%s, want %s", decision, DecisionNotFound)
	}
}

func TestToSegmentEvidenceKeepsIntroAndCreditsIndependent(t *testing.T) {
	intro := ToSegmentEvidence(IntroDetection{
		EpisodeID: "episode-1", StartSeconds: 505, EndSeconds: 568,
		Confidence: .97, AudioScore: .99, CoverageScore: 1, PositionScore: .95,
	}, "intro-v3")
	credits := ToSegmentEvidence(IntroDetection{
		EpisodeID: "episode-1", StartSeconds: 3140, EndSeconds: 3200,
		Confidence: .91, AudioScore: .95, CoverageScore: .8, PositionScore: 1, IsCredits: true,
	}, "intro-v3")
	if intro.Kind != DetectionIntro || intro.StartSeconds != 505 || intro.AlgorithmVersion != "intro-v3" {
		t.Fatalf("intro evidence=%+v", intro)
	}
	if credits.Kind != DetectionCredits || credits.StartSeconds != 3140 || credits.EndSeconds != 3200 {
		t.Fatalf("credits evidence=%+v", credits)
	}
}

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

func TestDetectSeasonCreditsDoesNotInventCreditsWithoutRepeatedEvidence(t *testing.T) {
	episodes := []EpisodeFingerprint{
		{EpisodeID: "e1", SecondsPerFingerprint: 1, Values: sequence(100, 1_200)},
		{EpisodeID: "e2", SecondsPerFingerprint: 1, Values: sequence(10_000, 1_200)},
	}

	credits := DetectSeasonCredits(episodes, IntroDetectionOptions{
		MinimumDurationSeconds: 20,
		MaximumDurationSeconds: 180,
		MinimumEpisodeCoverage: 1,
		MaximumBitDifference:   0,
	})
	if len(credits) != 0 {
		t.Fatalf("DetectSeasonCredits()=%#v, want no guessed credits", credits)
	}
}
