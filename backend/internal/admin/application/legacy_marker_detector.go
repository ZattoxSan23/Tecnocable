package application

import (
	"context"
	"math"

	"tecnocable-go/backend/internal/admin/domain"
)

// LegacyMarkerEvidenceLookup exposes prior V4 evidence as an input signal to
// V5. It deliberately does not expose or update player-facing episode fields.
type LegacyMarkerEvidenceLookup interface {
	ListLegacyMarkerEvidence(context.Context, MarkerAnalysisJob) ([]domain.SegmentEvidence, error)
}

// ExistingEvidenceDetector lets V5 audit work already completed by the
// season-wide detector. It is intentionally conservative: V4 did not include
// a narrative-end verifier or complete post-credit scan, so it can only create
// AUTO_REVIEW evidence, never an automatic playback instruction.
type ExistingEvidenceDetector struct {
	Lookup LegacyMarkerEvidenceLookup
}

func (detector ExistingEvidenceDetector) Detect(ctx context.Context, job MarkerAnalysisJob, _ MediaFeatureSet, progress func(MarkerAnalysisProgress)) ([]domain.MarkerCertificationEvidence, error) {
	if detector.Lookup == nil || job.EntityType != "EPISODE" {
		return nil, nil
	}
	if progress != nil {
		progress(MarkerAnalysisProgress{Stage: "VERIFYING", ProgressPercent: 72, Message: "Contrastando el consenso de la temporada con V5."})
	}
	items, err := detector.Lookup.ListLegacyMarkerEvidence(ctx, job)
	if err != nil {
		return nil, err
	}
	if progress != nil {
		progress(MarkerAnalysisProgress{Stage: "REFINING", ProgressPercent: 84, Message: "Preparando evidencia temporal para auditoría."})
	}
	result := make([]domain.MarkerCertificationEvidence, 0, len(items))
	seen := make(map[domain.DetectionKind]struct{}, len(items))
	for _, item := range items {
		if item.Scope != domain.DetectionScopeSeasonConsensus || item.StartSeconds <= 0 || item.EndSeconds <= item.StartSeconds {
			continue
		}
		if _, exists := seen[item.Kind]; exists {
			continue
		}
		seen[item.Kind] = struct{}{}
		strongSignals := 0
		if item.AudioScore >= .80 {
			strongSignals++
		}
		if item.VisualScore >= .88 {
			strongSignals++
		}
		if item.TextScore >= .80 {
			strongSignals++
		}
		if item.SceneScore >= .80 {
			strongSignals++
		}
		coverage := 0.0
		if item.ComparedCount > 0 {
			coverage = float64(item.SupportCount) / float64(item.ComparedCount)
		}
		if coverage >= .98 {
			strongSignals++
		}
		verification := domain.VerificationUnavailable
		if item.AudioScore >= .80 && item.VisualScore >= .88 {
			verification = domain.VerificationPass
		}
		result = append(result, domain.MarkerCertificationEvidence{
			ContentType:              domain.MarkerContentSeries,
			Kind:                     item.Kind,
			StartMillis:              item.StartSeconds * 1000,
			EndMillis:                item.EndSeconds * 1000,
			ExistenceConfidence:      clampMarkerScore(item.Confidence),
			BoundaryConfidence:       clampMarkerScore(math.Min(item.AudioScore, maxMarkerScore(item.VisualScore, item.AudioScore*.75))),
			StrongIndependentSignals: strongSignals,
			IndependentVerifier:      verification,
			NarrativeEnd:             domain.VerificationUnavailable,
			PostCreditsScan:          domain.VerificationUnavailable,
			CrossEpisodeScore:        clampMarkerScore(coverage),
			CrossEpisodeVerified:     item.SupportCount >= 2 && item.ComparedCount >= 2,
		})
	}
	if progress != nil {
		progress(MarkerAnalysisProgress{Stage: "POST_CREDITS_SCAN", ProgressPercent: 92, Message: "La evidencia anterior no sustituye el escaneo post-créditos V5."})
	}
	return result, nil
}

func clampMarkerScore(value float64) float64 {
	return math.Max(0, math.Min(1, value))
}

func maxMarkerScore(left, right float64) float64 {
	if left > right {
		return left
	}
	return right
}
