package domain

import (
	"math"
	"sort"
)

// DetectionScope records whether a candidate came from one episode or from
// pairwise season evidence. A candidate is not a player instruction by itself.
type DetectionScope string

const (
	DetectionScopeIndividual      DetectionScope = "INDIVIDUAL"
	DetectionScopeSeasonConsensus DetectionScope = "SEASON_CONSENSUS"
	DetectionScopeFinalDecision   DetectionScope = "FINAL_DECISION"
)

// DetectionCandidate preserves the evidence needed by Admin to explain a
// suggestion before a user confirms it or a calibrated policy auto-applies it.
type DetectionCandidate struct {
	EpisodeID      string
	SourceRevision string
	// ConsensusKey is assigned only when an upstream matcher has already
	// proved that ranges belong to the same repeated segment. It lets season
	// consensus keep a shared intro even when edits move it to another minute.
	ConsensusKey    string
	Kind            DetectionKind
	Scope           DetectionScope
	StartSeconds    int64
	EndSeconds      int64
	RawStartSeconds int64
	RawEndSeconds   int64
	AudioScore      float64
	VisualScore     float64
	SceneScore      float64
	TextScore       float64
	CoverageScore   float64
	PositionScore   float64
	Confidence      float64
	SupportCount    int
	ComparedCount   int
	Class           string
	Explanation     map[string]any
}

// CandidateDecisionPolicy makes automatic changes opt-in. Defaults are
// conservative so new detectors remain review-only until calibration proves
// their precision on real media.
type CandidateDecisionPolicy struct {
	AutoApplyEnabled bool
	RequireVisual    bool
}

const minimumCompleteConsensusAudioScore = .80

// DecideCandidate turns evidence into a safe action. Individual evidence is
// intentionally never enough to modify playback automatically.
func DecideCandidate(candidate DetectionCandidate, policy CandidateDecisionPolicy) DetectionDecision {
	if candidate.EndSeconds <= candidate.StartSeconds {
		return DecisionNotFound
	}
	if candidate.Scope != DetectionScopeSeasonConsensus {
		if candidate.Confidence < .75 {
			return DecisionNotFound
		}
		return DecisionReview
	}
	if policy.AutoApplyEnabled &&
		candidate.SupportCount >= 3 &&
		candidate.ComparedCount >= 3 &&
		candidate.CoverageScore >= 1 &&
		candidate.AudioScore >= minimumCompleteConsensusAudioScore &&
		candidate.PositionScore >= .70 &&
		(candidate.VisualScore == 0 || candidate.VisualScore >= .90) {
		// A zero visual score means the frame probe provided no usable signal;
		// it is not a contradiction. A real, weak visual match remains review.
		return DecisionAutoApply
	}
	if candidate.Confidence < .75 {
		return DecisionNotFound
	}
	return DecisionReview
}

// BuildSeasonConsensus clusters individual candidates by robust medians. It
// does not select an episode as a reference, so a differently edited first
// episode cannot bias every other episode.
func BuildSeasonConsensus(kind DetectionKind, individual []DetectionCandidate, eligibleEpisodes int) []DetectionCandidate {
	if eligibleEpisodes < 2 {
		return nil
	}
	items := make([]DetectionCandidate, 0, len(individual))
	for _, candidate := range individual {
		if candidate.Kind != kind || candidate.EndSeconds <= candidate.StartSeconds {
			continue
		}
		items = append(items, candidate)
	}
	if len(items) < 2 {
		return nil
	}
	sort.SliceStable(items, func(left, right int) bool {
		if items[left].StartSeconds == items[right].StartSeconds {
			return items[left].EpisodeID < items[right].EpisodeID
		}
		return items[left].StartSeconds < items[right].StartSeconds
	})

	groups := make([][]DetectionCandidate, 0, len(items))
	for _, candidate := range items {
		best := -1
		bestDistance := int64(math.MaxInt64)
		for index, group := range groups {
			if containsEpisode(group, candidate.EpisodeID) {
				continue
			}
			// A timestamped audio cluster is stronger evidence than absolute
			// placement. Do not split the same opening merely because a cold
			// open, recap or regional edit moved it later in an episode.
			if candidate.ConsensusKey != "" || group[0].ConsensusKey != "" {
				if candidate.ConsensusKey == group[0].ConsensusKey {
					best = index
					break
				}
				continue
			}
			startMedian, durationMedian := groupMedians(group)
			startDistance := abs64(candidate.StartSeconds - startMedian)
			durationDistance := abs64((candidate.EndSeconds - candidate.StartSeconds) - durationMedian)
			if startDistance <= consensusStartToleranceSeconds && durationDistance <= consensusDurationToleranceSeconds && startDistance+durationDistance < bestDistance {
				best, bestDistance = index, startDistance+durationDistance
			}
		}
		if best < 0 {
			groups = append(groups, []DetectionCandidate{candidate})
			continue
		}
		groups[best] = append(groups[best], candidate)
	}

	result := make([]DetectionCandidate, 0, len(items))
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		result = append(result, consensusCandidates(kind, group, eligibleEpisodes)...)
	}
	sort.SliceStable(result, func(left, right int) bool {
		if result[left].EpisodeID == result[right].EpisodeID {
			return result[left].StartSeconds < result[right].StartSeconds
		}
		return result[left].EpisodeID < result[right].EpisodeID
	})
	return result
}

const (
	consensusStartToleranceSeconds    int64 = 20
	consensusDurationToleranceSeconds int64 = 20
)

func consensusCandidates(kind DetectionKind, group []DetectionCandidate, eligibleEpisodes int) []DetectionCandidate {
	starts := make([]int64, 0, len(group))
	durations := make([]int64, 0, len(group))
	audio := make([]float64, 0, len(group))
	visual := make([]float64, 0, len(group))
	scene := make([]float64, 0, len(group))
	text := make([]float64, 0, len(group))
	position := make([]float64, 0, len(group))
	confidence := make([]float64, 0, len(group))
	for _, candidate := range group {
		starts = append(starts, candidate.StartSeconds)
		durations = append(durations, candidate.EndSeconds-candidate.StartSeconds)
		audio = append(audio, candidate.AudioScore)
		visual = append(visual, candidate.VisualScore)
		scene = append(scene, candidate.SceneScore)
		text = append(text, candidate.TextScore)
		position = append(position, candidate.PositionScore)
		confidence = append(confidence, candidate.Confidence)
	}
	coverage := float64(len(group)) / float64(eligibleEpisodes)
	result := make([]DetectionCandidate, 0, len(group))
	for _, source := range group {
		candidate := source
		candidate.Kind = kind
		candidate.Scope = DetectionScopeSeasonConsensus
		candidate.RawStartSeconds = source.StartSeconds
		candidate.RawEndSeconds = source.EndSeconds
		candidate.AudioScore = medianFloat(audio)
		candidate.VisualScore = medianFloat(visual)
		candidate.SceneScore = medianFloat(scene)
		candidate.TextScore = medianFloat(text)
		candidate.PositionScore = medianFloat(position)
		candidate.Confidence = medianFloat(confidence)
		candidate.CoverageScore = coverage
		candidate.SupportCount = len(group)
		candidate.ComparedCount = eligibleEpisodes
		candidate.Class = candidateClass(kind)
		candidate.Explanation = map[string]any{
			"detector":                "v4-pairwise-median-consensus",
			"support_count":           len(group),
			"compared_count":          eligibleEpisodes,
			"median_start_seconds":    medianInt(starts),
			"median_duration_seconds": medianInt(durations),
		}
		result = append(result, candidate)
	}
	return result
}

func containsEpisode(group []DetectionCandidate, episodeID string) bool {
	for _, candidate := range group {
		if candidate.EpisodeID == episodeID {
			return true
		}
	}
	return false
}

func groupMedians(group []DetectionCandidate) (int64, int64) {
	starts := make([]int64, 0, len(group))
	durations := make([]int64, 0, len(group))
	for _, candidate := range group {
		starts = append(starts, candidate.StartSeconds)
		durations = append(durations, candidate.EndSeconds-candidate.StartSeconds)
	}
	return medianInt(starts), medianInt(durations)
}

func medianInt(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}
	copyValues := append([]int64(nil), values...)
	sort.Slice(copyValues, func(left, right int) bool { return copyValues[left] < copyValues[right] })
	return copyValues[(len(copyValues)-1)/2]
}

func medianFloat(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copyValues := append([]float64(nil), values...)
	sort.Float64s(copyValues)
	return copyValues[(len(copyValues)-1)/2]
}

func abs64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}
