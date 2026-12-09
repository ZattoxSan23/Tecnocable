package domain

import "testing"

func TestDecideCandidateNeverAutoAppliesIndividualEvidence(t *testing.T) {
	decision := DecideCandidate(DetectionCandidate{
		EpisodeID: "episode-1", Kind: DetectionIntro, Scope: DetectionScopeIndividual,
		StartSeconds: 300, EndSeconds: 360, AudioScore: .995, VisualScore: .96,
		CoverageScore: 1, PositionScore: .9, Confidence: .995, SupportCount: 1, ComparedCount: 1,
	}, CandidateDecisionPolicy{AutoApplyEnabled: true})
	if decision != DecisionReview {
		t.Fatalf("decision=%s, want %s", decision, DecisionReview)
	}
}

func TestBuildSeasonConsensusRequiresReviewWithTwoEpisodes(t *testing.T) {
	consensus := BuildSeasonConsensus(DetectionIntro, []DetectionCandidate{
		strongIndividualCandidate("episode-1", 301, 361),
		strongIndividualCandidate("episode-2", 308, 368),
	}, 2)
	if len(consensus) != 2 {
		t.Fatalf("consensus=%+v, want two episode candidates", consensus)
	}
	for _, candidate := range consensus {
		if candidate.Scope != DetectionScopeSeasonConsensus || candidate.SupportCount != 2 || candidate.ComparedCount != 2 {
			t.Fatalf("candidate=%+v", candidate)
		}
		if got := DecideCandidate(candidate, CandidateDecisionPolicy{AutoApplyEnabled: true}); got != DecisionReview {
			t.Fatalf("two-episode decision=%s, want review", got)
		}
	}
}

func TestBuildSeasonConsensusAutoAppliesOnlyThreeFullySupportedCandidates(t *testing.T) {
	consensus := BuildSeasonConsensus(DetectionIntro, []DetectionCandidate{
		strongIndividualCandidate("episode-1", 300, 360),
		strongIndividualCandidate("episode-2", 307, 367),
		strongIndividualCandidate("episode-3", 294, 354),
	}, 3)
	if len(consensus) != 3 {
		t.Fatalf("consensus=%+v, want three episode candidates", consensus)
	}
	for _, candidate := range consensus {
		if candidate.SupportCount != 3 || candidate.ComparedCount != 3 || candidate.CoverageScore != 1 {
			t.Fatalf("candidate=%+v", candidate)
		}
		if got := DecideCandidate(candidate, CandidateDecisionPolicy{AutoApplyEnabled: true}); got != DecisionAutoApply {
			t.Fatalf("three-episode decision=%s, want %s", got, DecisionAutoApply)
		}
	}
}

func TestDecideCandidateAutoAppliesThreeWayAudioConsensusWithoutVisualSignal(t *testing.T) {
	candidate := strongIndividualCandidate("episode-1", 183, 194)
	candidate.Scope = DetectionScopeSeasonConsensus
	candidate.AudioScore = .808
	candidate.VisualScore = 0 // The visual probe can be unavailable or inconclusive.
	candidate.Confidence = .566
	candidate.SupportCount = 3
	candidate.ComparedCount = 3
	candidate.CoverageScore = 1

	if got := DecideCandidate(candidate, CandidateDecisionPolicy{AutoApplyEnabled: true, RequireVisual: true}); got != DecisionAutoApply {
		t.Fatalf("decision=%s, want %s for a complete three-episode audio consensus", got, DecisionAutoApply)
	}
}

func TestBuildSeasonConsensusKeepsSharedAudioClusterAtDifferentOffsets(t *testing.T) {
	first := strongIndividualCandidate("episode-1", 300, 360)
	second := strongIndividualCandidate("episode-2", 540, 600)
	third := strongIndividualCandidate("episode-3", 720, 780)
	for index := range []*DetectionCandidate{&first, &second, &third} {
		// The segment-map matcher already established that these ranges carry
		// the same audio. Their absolute positions must not split the group.
		[]*DetectionCandidate{&first, &second, &third}[index].ConsensusKey = "audio-cluster-1"
	}

	consensus := BuildSeasonConsensus(DetectionIntro, []DetectionCandidate{first, second, third}, 3)
	if len(consensus) != 3 {
		t.Fatalf("consensus=%+v, want three candidates from the shared audio cluster", consensus)
	}
	for _, candidate := range consensus {
		if candidate.SupportCount != 3 || candidate.CoverageScore != 1 {
			t.Fatalf("candidate=%+v", candidate)
		}
	}
}

func TestBuildSeasonConsensusKeepsOutlierIndividual(t *testing.T) {
	consensus := BuildSeasonConsensus(DetectionIntro, []DetectionCandidate{
		strongIndividualCandidate("episode-1", 300, 360),
		strongIndividualCandidate("episode-2", 306, 366),
		strongIndividualCandidate("episode-3", 980, 1_040),
	}, 3)
	if len(consensus) != 2 {
		t.Fatalf("consensus=%+v, want only the matching pair", consensus)
	}
	for _, candidate := range consensus {
		if candidate.EpisodeID == "episode-3" || candidate.SupportCount != 2 || candidate.ComparedCount != 3 {
			t.Fatalf("unexpected consensus candidate=%+v", candidate)
		}
		if got := DecideCandidate(candidate, CandidateDecisionPolicy{AutoApplyEnabled: true}); got != DecisionReview {
			t.Fatalf("partial coverage decision=%s, want review", got)
		}
	}
}

func TestBuildSeasonConsensusSeparatesCreditsFromPostCredits(t *testing.T) {
	creditOne := strongIndividualCandidate("episode-1", 2_800, 2_860)
	creditOne.Kind = DetectionCredits
	creditTwo := strongIndividualCandidate("episode-2", 2_810, 2_870)
	creditTwo.Kind = DetectionCredits
	credits := BuildSeasonConsensus(DetectionCredits, []DetectionCandidate{
		creditOne,
		creditTwo,
	}, 2)
	postCreditOne := strongIndividualCandidate("episode-1", 2_900, 2_930)
	postCreditOne.Kind = DetectionPostCredits
	postCreditTwo := strongIndividualCandidate("episode-2", 2_910, 2_940)
	postCreditTwo.Kind = DetectionPostCredits
	postCredits := BuildSeasonConsensus(DetectionPostCredits, []DetectionCandidate{
		postCreditOne,
		postCreditTwo,
	}, 2)
	if len(credits) != 2 || len(postCredits) != 2 || credits[0].Kind != DetectionCredits || postCredits[0].Kind != DetectionPostCredits {
		t.Fatalf("credits=%+v postCredits=%+v", credits, postCredits)
	}
}

func strongIndividualCandidate(episodeID string, start, end int64) DetectionCandidate {
	return DetectionCandidate{
		EpisodeID: episodeID, Kind: DetectionIntro, Scope: DetectionScopeIndividual,
		StartSeconds: start, EndSeconds: end, AudioScore: .995, VisualScore: .95,
		CoverageScore: 1, PositionScore: .9, Confidence: .995, SupportCount: 1, ComparedCount: 1,
	}
}
