package domain

import (
	"math"
	"math/bits"
)

// EpisodeFingerprint is technology-neutral. A Chromaprint adapter may produce it,
// but the detection rule remains testable without ffmpeg/fpcalc.
type EpisodeFingerprint struct {
	EpisodeID             string
	SecondsPerFingerprint float64
	Values                []uint32
}

type IntroDetectionOptions struct {
	MinimumDurationSeconds int
	MaximumDurationSeconds int
	SearchWindowSeconds    int
	MinimumEpisodeCoverage float64
	MaximumBitDifference   int
}

type IntroDetection struct {
	EpisodeID                                string
	StartSeconds, EndSeconds                 int64
	AudioScore, VisualScore                  float64
	CoverageScore, PositionScore, Confidence float64
	IsCredits                                bool // true if this detection is for credits/ED at the end
}

type SeasonDetectionResult struct {
	Evidence         []SegmentEvidence
	EligibleEpisodes int
	AutoApplyEnabled bool
}

type fingerprintMatch struct {
	referenceStart int
	targetStart    int
	length         int
	quality        float64
	target         int
}

// DetectSeasonIntros finds a repeated audio window while allowing each episode
// to place that window at a different timestamp. Fingerprints are sampled to
// roughly one value per second to keep season analysis bounded.
func DetectSeasonIntros(input []EpisodeFingerprint, options IntroDetectionOptions) []IntroDetection {
	if len(input) < 2 || options.MinimumDurationSeconds <= 0 || options.MaximumDurationSeconds < options.MinimumDurationSeconds {
		return nil
	}
	if options.MinimumEpisodeCoverage <= 0 || options.MinimumEpisodeCoverage > 1 {
		options.MinimumEpisodeCoverage = 0.66
	}
	searchWindow := options.SearchWindowSeconds
	if searchWindow <= 0 {
		searchWindow = options.MaximumDurationSeconds
	}
	episodes := make([]EpisodeFingerprint, 0, len(input))
	for _, episode := range input {
		normalized := normalizeFingerprint(episode, searchWindow)
		if len(normalized.Values) >= options.MinimumDurationSeconds {
			episodes = append(episodes, normalized)
		}
	}
	minimumEpisodes := int(math.Ceil(float64(len(episodes)) * options.MinimumEpisodeCoverage))
	if len(episodes) < 2 || minimumEpisodes < 2 {
		minimumEpisodes = 2
	}

	var bestReference int
	var bestCluster []fingerprintMatch
	for reference := range episodes {
		matches := make([]fingerprintMatch, 0, len(episodes)-1)
		for target := range episodes {
			if target == reference {
				continue
			}
			match := longestFingerprintMatch(episodes[reference].Values, episodes[target].Values, options.MaximumBitDifference)
			if match.length > options.MaximumDurationSeconds {
				match.length = options.MaximumDurationSeconds
			}
			match.target = target
			if match.length >= options.MinimumDurationSeconds {
				matches = append(matches, match)
			}
		}
		cluster := largestOverlappingCluster(matches, options.MinimumDurationSeconds)
		if len(cluster) > len(bestCluster) || (len(cluster) == len(bestCluster) && totalMatchLength(cluster) > totalMatchLength(bestCluster)) {
			bestReference = reference
			bestCluster = cluster
		}
	}
	if len(bestCluster)+1 < minimumEpisodes {
		return nil
	}

	coverage := float64(len(bestCluster)+1) / float64(len(episodes))
	refStart, refEnd := commonReferenceWindow(bestCluster)
	result := make([]IntroDetection, 0, len(bestCluster)+1)
	result = append(result, IntroDetection{
		EpisodeID:     episodes[bestReference].EpisodeID,
		StartSeconds:  int64(refStart),
		EndSeconds:    int64(refEnd),
		AudioScore:    1,
		CoverageScore: coverage,
		PositionScore: 1,
		Confidence:    coverage,
	})
	for _, match := range bestCluster {
		startOffset := refStart - match.referenceStart
		endOffset := match.referenceStart + match.length - refEnd
		start := match.targetStart + startOffset
		end := match.targetStart + match.length - endOffset
		if start < 0 || end <= start {
			continue
		}
		result = append(result, IntroDetection{
			EpisodeID:    episodes[match.target].EpisodeID,
			StartSeconds: int64(start), EndSeconds: int64(end),
			AudioScore: match.quality, CoverageScore: coverage, PositionScore: 1,
			Confidence: clamp01(match.quality * coverage),
		})
	}
	return result
}

// ToSegmentEvidence converts the compatibility detector result into the v3
// persistence contract. Future extractors can populate stronger independent
// scores without changing repository or player safety rules.
func ToSegmentEvidence(detection IntroDetection, algorithmVersion string) SegmentEvidence {
	kind := DetectionIntro
	class := "UNKNOWN"
	if detection.IsCredits {
		kind = DetectionCredits
		class = "CREDITS"
	}
	audio := detection.AudioScore
	if audio == 0 {
		audio = detection.Confidence
	}
	coverage := detection.CoverageScore
	if coverage == 0 {
		coverage = detection.Confidence
	}
	position := detection.PositionScore
	if position == 0 {
		position = 1
	}
	return SegmentEvidence{
		EpisodeID:        detection.EpisodeID,
		AlgorithmVersion: algorithmVersion,
		Kind:             kind,
		StartSeconds:     detection.StartSeconds,
		EndSeconds:       detection.EndSeconds,
		AudioScore:       clamp01(audio),
		VisualScore:      clamp01(detection.VisualScore),
		CoverageScore:    clamp01(coverage),
		PositionScore:    clamp01(position),
		Confidence:       clamp01(detection.Confidence),
		Class:            class,
		Explanation:      map[string]any{"detector": "chromaprint-v1"},
	}
}

// DetectSeasonCredits finds a repeated pattern near the end of episodes (credits/ED).
// Uses the same logic as intros but scans the last MaximumDurationSeconds of each episode.
func DetectSeasonCredits(input []EpisodeFingerprint, options IntroDetectionOptions) []IntroDetection {
	if len(input) == 0 {
		return nil
	}
	window := options.MaximumDurationSeconds
	if window <= 0 {
		window = 180
	}
	endEpisodes := make([]EpisodeFingerprint, 0, len(input))
	offsets := make(map[string]int64, len(input))
	fullLen := make(map[string]int64, len(input))
	for _, episode := range input {
		step := episode.SecondsPerFingerprint
		if step <= 0 {
			step = 1
		}
		total := int64(math.Round(float64(len(episode.Values)) * step))
		fullLen[episode.EpisodeID] = total
		windowSamples := int(math.Round(float64(window) / step))
		if windowSamples < 1 {
			windowSamples = 1
		}
		startIdx := 0
		if len(episode.Values) > windowSamples {
			startIdx = len(episode.Values) - windowSamples
		}
		offsets[episode.EpisodeID] = int64(math.Round(float64(startIdx) * step))
		endEpisodes = append(endEpisodes, EpisodeFingerprint{
			EpisodeID:             episode.EpisodeID,
			SecondsPerFingerprint: step,
			Values:                episode.Values[startIdx:],
		})
	}
	var detections []IntroDetection
	if len(endEpisodes) >= 2 {
		detections = DetectSeasonIntros(endEpisodes, options)
	}
	for i := range detections {
		detections[i].StartSeconds += offsets[detections[i].EpisodeID]
		detections[i].EndSeconds += offsets[detections[i].EpisodeID]
		detections[i].IsCredits = true
		if full := fullLen[detections[i].EpisodeID]; detections[i].EndSeconds > full {
			detections[i].EndSeconds = full
		}
	}
	return detections
}

func normalizeFingerprint(episode EpisodeFingerprint, maximumSeconds int) EpisodeFingerprint {
	step := episode.SecondsPerFingerprint
	if step <= 0 {
		step = 1
	}
	stride := int(math.Max(1, math.Round(1/step)))
	limit := len(episode.Values)
	if rawLimit := int(float64(maximumSeconds) / step); rawLimit < limit {
		limit = rawLimit
	}
	values := make([]uint32, 0, limit/stride+1)
	for index := 0; index < limit; index += stride {
		end := min(index+stride, limit)
		values = append(values, fingerprintMajority(episode.Values[index:end]))
	}
	episode.Values = values
	episode.SecondsPerFingerprint = 1
	return episode
}

// fingerprintMajority collapses the high-frequency Chromaprint frames within
// one second. Choosing the first frame made equal intros fail whenever their
// audio started at a different sub-second phase in each episode.
func fingerprintMajority(values []uint32) uint32 {
	var result uint32
	for bit := range 32 {
		mask := uint32(1) << bit
		set := 0
		for _, value := range values {
			if value&mask != 0 {
				set++
			}
		}
		if set*2 >= len(values) {
			result |= mask
		}
	}
	return result
}

func longestFingerprintMatch(reference, target []uint32, maxDifference int) fingerprintMatch {
	if len(reference) == 0 || len(target) == 0 || maxDifference < 0 {
		return fingerprintMatch{}
	}
	// Encoded versions of the same opening can contain an occasional noisy
	// Chromaprint frame. Match by a low average Hamming distance on each time
	// diagonal instead of breaking an otherwise valid segment at that frame.
	// A bounded per-frame outlier still prevents unrelated audio from forming a
	// long match by averaging random fingerprints together.
	softDifferenceLimit := min(32, maxDifference+8)
	best := fingerprintMatch{}
	for shift := 1 - len(target); shift < len(reference); shift++ {
		referenceStart, targetStart := max(0, shift), max(0, -shift)
		length := min(len(reference)-referenceStart, len(target)-targetStart)
		differences := make([]int, length)
		windowStart, distanceSum := 0, 0
		for offset := 0; offset < length; offset++ {
			difference := bits.OnesCount32(reference[referenceStart+offset] ^ target[targetStart+offset])
			if difference > softDifferenceLimit {
				windowStart, distanceSum = offset+1, 0
				continue
			}
			differences[offset] = difference
			distanceSum += difference
			for windowStart <= offset && distanceSum > maxDifference*(offset-windowStart+1) {
				distanceSum -= differences[windowStart]
				windowStart++
			}
			windowLength := offset - windowStart + 1
			if windowLength <= best.length {
				continue
			}
			best = fingerprintMatch{
				referenceStart: referenceStart + windowStart,
				targetStart:    targetStart + windowStart,
				length:         windowLength,
				quality:        1 - float64(distanceSum)/float64(32*windowLength),
			}
		}
	}
	return best
}

func largestOverlappingCluster(matches []fingerprintMatch, minimumOverlap int) []fingerprintMatch {
	var best []fingerprintMatch
	for _, anchor := range matches {
		cluster := []fingerprintMatch{anchor}
		anchorEnd := anchor.referenceStart + anchor.length
		for _, candidate := range matches {
			if candidate.target == anchor.target {
				continue
			}
			end := candidate.referenceStart + candidate.length
			overlap := min(anchorEnd, end) - max(anchor.referenceStart, candidate.referenceStart)
			if overlap >= minimumOverlap {
				cluster = append(cluster, candidate)
			}
		}
		if len(cluster) > len(best) || (len(cluster) == len(best) && totalMatchLength(cluster) > totalMatchLength(best)) {
			best = cluster
		}
	}
	return best
}

func commonReferenceWindow(matches []fingerprintMatch) (int, int) {
	start, end := matches[0].referenceStart, matches[0].referenceStart+matches[0].length
	for _, match := range matches[1:] {
		start = max(start, match.referenceStart)
		end = min(end, match.referenceStart+match.length)
	}
	return start, end
}

func totalMatchLength(matches []fingerprintMatch) int {
	total := 0
	for _, match := range matches {
		total += match.length
	}
	return total
}

func clamp01(value float64) float64 { return math.Max(0, math.Min(1, value)) }
