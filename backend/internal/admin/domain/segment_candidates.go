package domain

import (
	"math"
	"sort"
)

type EpisodeSegment struct {
	StartSeconds          int64
	DurationSeconds       int64
	Values                []uint32
	SecondsPerFingerprint float64
	Zone                  string
}

type EpisodeSegmentMap struct {
	EpisodeID       string
	SourceRevision  string
	DurationSeconds int64
	Segments        []EpisodeSegment
}

type EpisodeRange struct {
	EpisodeID                string
	StartSeconds, EndSeconds int64
}

type SegmentCandidate struct {
	Kind          DetectionKind
	Class         string
	Ranges        []EpisodeRange
	AudioScore    float64
	CoverageScore float64
	PositionScore float64
}

type DetectionPolicy struct {
	MinimumDurationSeconds int
	MaximumDurationSeconds int
	MinimumEpisodeCoverage float64
	MaximumBitDifference   int
}

type segmentCandidateMatch struct {
	fingerprintMatch
	targetEpisode       int
	targetSegmentOffset int64
}

// DiscoverRepeatedSegments compares bounded, timestamped samples. It keeps
// the position carried by each segment, so a common theme can be found at
// minute 5 in one episode and minute 9 in another.
func DiscoverRepeatedSegments(maps []EpisodeSegmentMap, kind DetectionKind, policy DetectionPolicy) []SegmentCandidate {
	if len(maps) < 2 || policy.MinimumDurationSeconds <= 0 || policy.MaximumDurationSeconds < policy.MinimumDurationSeconds {
		return nil
	}
	if policy.MinimumEpisodeCoverage <= 0 || policy.MinimumEpisodeCoverage > 1 {
		policy.MinimumEpisodeCoverage = .66
	}
	maps = normalizeSegmentMaps(maps)
	minimumEpisodes := max(2, int(math.Ceil(float64(len(maps))*policy.MinimumEpisodeCoverage)))
	candidates := make([]SegmentCandidate, 0)
	for referenceIndex, reference := range maps {
		for _, referenceSegment := range reference.Segments {
			if len(referenceSegment.Values) < policy.MinimumDurationSeconds {
				continue
			}
			matches := bestSegmentMatches(referenceSegment, maps, referenceIndex, policy)
			for _, cluster := range overlappingSegmentClusters(matches, policy.MinimumDurationSeconds) {
				if len(cluster)+1 < minimumEpisodes {
					continue
				}
				referenceStart, referenceEnd := segmentReferenceWindow(cluster)
				if referenceEnd-referenceStart < policy.MinimumDurationSeconds {
					continue
				}
				ranges := []EpisodeRange{{
					EpisodeID: reference.EpisodeID, StartSeconds: referenceSegment.StartSeconds + int64(referenceStart), EndSeconds: referenceSegment.StartSeconds + int64(referenceEnd),
				}}
				audio := 1.0
				for _, match := range cluster {
					startOffset := referenceStart - match.referenceStart
					endOffset := match.referenceStart + match.length - referenceEnd
					start := match.targetSegmentOffset + int64(match.targetStart+startOffset)
					end := match.targetSegmentOffset + int64(match.targetStart+match.length-endOffset)
					if start < 0 || end <= start {
						continue
					}
					ranges = append(ranges, EpisodeRange{EpisodeID: maps[match.targetEpisode].EpisodeID, StartSeconds: start, EndSeconds: end})
					audio += match.quality
				}
				if len(ranges) < minimumEpisodes {
					continue
				}
				candidates = append(candidates, SegmentCandidate{
					Kind: kind, Class: candidateClass(kind), Ranges: ranges,
					AudioScore: audio / float64(len(ranges)), CoverageScore: float64(len(ranges)) / float64(len(maps)), PositionScore: 1,
				})
			}
		}
	}
	sort.SliceStable(candidates, func(left, right int) bool {
		if candidates[left].CoverageScore != candidates[right].CoverageScore {
			return candidates[left].CoverageScore > candidates[right].CoverageScore
		}
		return candidates[left].AudioScore > candidates[right].AudioScore
	})
	return candidates
}

func normalizeSegmentMaps(input []EpisodeSegmentMap) []EpisodeSegmentMap {
	maps := make([]EpisodeSegmentMap, 0, len(input))
	for _, item := range input {
		normalized := item
		normalized.Segments = make([]EpisodeSegment, 0, len(item.Segments))
		for _, segment := range item.Segments {
			maximumSeconds := int(segment.DurationSeconds)
			if maximumSeconds <= 0 {
				maximumSeconds = len(segment.Values)
			}
			fingerprint := normalizeFingerprint(EpisodeFingerprint{Values: segment.Values, SecondsPerFingerprint: segment.SecondsPerFingerprint}, maximumSeconds)
			segment.Values = fingerprint.Values
			segment.SecondsPerFingerprint = fingerprint.SecondsPerFingerprint
			normalized.Segments = append(normalized.Segments, segment)
		}
		normalized.Segments = mergeContiguousSegments(normalized.Segments)
		maps = append(maps, normalized)
	}
	return maps
}

// mergeContiguousSegments joins dense windows from the same zone. The
// extractor deliberately keeps each fetch small for resilient HTTP seeking,
// but a title sequence can cross a 24-second fetch boundary. Matching the
// joined audio keeps its real start timestamp while recovering the full run.
func mergeContiguousSegments(input []EpisodeSegment) []EpisodeSegment {
	if len(input) < 2 {
		return input
	}
	segments := append([]EpisodeSegment(nil), input...)
	sort.SliceStable(segments, func(left, right int) bool {
		return segments[left].StartSeconds < segments[right].StartSeconds
	})
	merged := make([]EpisodeSegment, 0, len(segments))
	for _, segment := range segments {
		if len(merged) == 0 {
			merged = append(merged, segment)
			continue
		}
		previous := &merged[len(merged)-1]
		contiguous := previous.Zone == segment.Zone &&
			previous.DurationSeconds > 0 && segment.DurationSeconds > 0 &&
			previous.StartSeconds+previous.DurationSeconds == segment.StartSeconds &&
			previous.SecondsPerFingerprint == segment.SecondsPerFingerprint
		if !contiguous {
			merged = append(merged, segment)
			continue
		}
		previous.Values = append(previous.Values, segment.Values...)
		previous.DurationSeconds += segment.DurationSeconds
	}
	return merged
}

func bestSegmentMatches(reference EpisodeSegment, maps []EpisodeSegmentMap, referenceIndex int, policy DetectionPolicy) []segmentCandidateMatch {
	matches := make([]segmentCandidateMatch, 0, len(maps)-1)
	for targetIndex, target := range maps {
		if targetIndex == referenceIndex {
			continue
		}
		best := segmentCandidateMatch{fingerprintMatch: fingerprintMatch{length: -1}}
		for _, segment := range target.Segments {
			match := longestFingerprintMatch(reference.Values, segment.Values, policy.MaximumBitDifference)
			if match.length > policy.MaximumDurationSeconds {
				match.length = policy.MaximumDurationSeconds
			}
			if match.length > best.length {
				best = segmentCandidateMatch{fingerprintMatch: match, targetEpisode: targetIndex, targetSegmentOffset: segment.StartSeconds}
			}
		}
		if best.length >= policy.MinimumDurationSeconds {
			matches = append(matches, best)
		}
	}
	return matches
}

func overlappingSegmentClusters(matches []segmentCandidateMatch, minimumOverlap int) [][]segmentCandidateMatch {
	clusters := make([][]segmentCandidateMatch, 0, len(matches))
	for _, anchor := range matches {
		cluster := []segmentCandidateMatch{anchor}
		anchorEnd := anchor.referenceStart + anchor.length
		for _, candidate := range matches {
			if candidate.targetEpisode == anchor.targetEpisode {
				continue
			}
			candidateEnd := candidate.referenceStart + candidate.length
			if min(anchorEnd, candidateEnd)-max(anchor.referenceStart, candidate.referenceStart) >= minimumOverlap {
				cluster = append(cluster, candidate)
			}
		}
		clusters = append(clusters, cluster)
	}
	return clusters
}

func segmentReferenceWindow(matches []segmentCandidateMatch) (int, int) {
	start, end := matches[0].referenceStart, matches[0].referenceStart+matches[0].length
	for _, match := range matches[1:] {
		start = max(start, match.referenceStart)
		end = min(end, match.referenceStart+match.length)
	}
	return start, end
}

func candidateClass(kind DetectionKind) string {
	if kind == DetectionCredits {
		return "CREDITS"
	}
	return "UNKNOWN"
}
