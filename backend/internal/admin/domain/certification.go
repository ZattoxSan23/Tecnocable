package domain

// MarkerContentType controls the safety policy. Movies cannot rely on a
// season-wide comparison while series can provide that additional evidence.
type MarkerContentType string

const (
	MarkerContentMovie   MarkerContentType = "MOVIE"
	MarkerContentSeries  MarkerContentType = "SERIES"
	MarkerContentChannel MarkerContentType = "CHANNEL"
)

type VerificationOutcome string

const (
	VerificationPass        VerificationOutcome = "PASS"
	VerificationFail        VerificationOutcome = "FAIL"
	VerificationUnavailable VerificationOutcome = "UNAVAILABLE"
)

// MarkerCertificationStatus is intentionally independent from a detector's
// raw score. Only certified or human-controlled values can reach playback.
type MarkerCertificationStatus string

const (
	CertificationAutoCertified  MarkerCertificationStatus = "AUTO_CERTIFIED"
	CertificationAutoReview     MarkerCertificationStatus = "AUTO_REVIEW"
	CertificationHumanCertified MarkerCertificationStatus = "HUMAN_CERTIFIED"
	CertificationManual         MarkerCertificationStatus = "MANUAL"
	CertificationRejected       MarkerCertificationStatus = "REJECTED"
	CertificationFailed         MarkerCertificationStatus = "FAILED"
)

type MarkerCertificationEvidence struct {
	ContentType              MarkerContentType
	Kind                     DetectionKind
	StartMillis              int64
	EndMillis                int64
	ExistenceConfidence      float64
	BoundaryConfidence       float64
	StrongIndependentSignals int
	IndependentVerifier      VerificationOutcome
	NarrativeEnd             VerificationOutcome
	PostCreditsScan          VerificationOutcome
	CrossEpisodeScore        float64
	CrossEpisodeVerified     bool
	Contradictions           int
}

type MarkerCertification struct {
	Status MarkerCertificationStatus
	Locked bool
	Reason string
}

const (
	minimumExistenceConfidence = .9995
	minimumBoundaryConfidence  = .995
	minimumCrossEpisodeScore   = .98
)

// CertifyMarker always returns a decision. Incomplete or conflicting evidence
// becomes AUTO_REVIEW rather than an unsafe player marker.
func CertifyMarker(evidence MarkerCertificationEvidence) MarkerCertification {
	if evidence.StartMillis <= 0 || !validMarkerKind(evidence.Kind) {
		return MarkerCertification{Status: CertificationRejected, Reason: "INVALID_MARKER"}
	}
	if evidence.Kind == DetectionIntro && evidence.EndMillis <= evidence.StartMillis {
		return MarkerCertification{Status: CertificationRejected, Reason: "INVALID_INTRO_RANGE"}
	}
	if evidence.ExistenceConfidence < minimumExistenceConfidence {
		return MarkerCertification{Status: CertificationAutoReview, Reason: "EXISTENCE_CONFIDENCE"}
	}
	if evidence.BoundaryConfidence < minimumBoundaryConfidence {
		return MarkerCertification{Status: CertificationAutoReview, Reason: "BOUNDARY_CONFIDENCE"}
	}
	if evidence.StrongIndependentSignals < 3 {
		return MarkerCertification{Status: CertificationAutoReview, Reason: "INSUFFICIENT_SIGNALS"}
	}
	if evidence.Contradictions > 0 {
		return MarkerCertification{Status: CertificationAutoReview, Reason: "CONTRADICTION"}
	}
	if evidence.IndependentVerifier != VerificationPass || evidence.NarrativeEnd != VerificationPass || evidence.PostCreditsScan != VerificationPass {
		return MarkerCertification{Status: CertificationAutoReview, Reason: "INDEPENDENT_VERIFICATION"}
	}
	if evidence.ContentType == MarkerContentSeries && (!evidence.CrossEpisodeVerified || evidence.CrossEpisodeScore < minimumCrossEpisodeScore) {
		return MarkerCertification{Status: CertificationAutoReview, Reason: "CROSS_EPISODE"}
	}
	return MarkerCertification{Status: CertificationAutoCertified, Reason: "CERTIFIED"}
}

func (certification MarkerCertification) PlaybackEligible() bool {
	switch certification.Status {
	case CertificationAutoCertified, CertificationHumanCertified, CertificationManual:
		return true
	default:
		return false
	}
}

func (certification MarkerCertification) CanBeReplacedAutomatically() bool {
	return !certification.Locked && certification.Status != CertificationManual
}

// ConfirmMarkerForPlayback is a human decision, not a detector score. It is
// locked immediately so all future automatic runs preserve the audited value.
func ConfirmMarkerForPlayback() MarkerCertification {
	return MarkerCertification{Status: CertificationHumanCertified, Locked: true, Reason: "HUMAN_CERTIFIED"}
}

func RejectMarkerForPlayback() MarkerCertification {
	return MarkerCertification{Status: CertificationRejected, Reason: "REJECTED_BY_HUMAN"}
}

func validMarkerKind(kind DetectionKind) bool {
	return kind == DetectionIntro || kind == DetectionCredits || kind == DetectionPostCredits
}
