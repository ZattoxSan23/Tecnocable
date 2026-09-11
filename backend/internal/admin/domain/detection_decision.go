package domain

type DetectionKind string

const (
	DetectionIntro       DetectionKind = "INTRO"
	DetectionCredits     DetectionKind = "CREDITS"
	DetectionPostCredits DetectionKind = "POST_CREDITS"
)

type DetectionDecision string

const (
	DecisionAutoApply DetectionDecision = "AUTO_APPLY"
	DecisionReview    DetectionDecision = "REVIEW"
	DecisionNotFound  DetectionDecision = "NOT_FOUND"
)

// SegmentEvidence is the complete, explainable result for one episode and
// one kind of segment. A zero VisualScore means that visual validation was not
// available; it is never counted as positive evidence.
type SegmentEvidence struct {
	EpisodeID, AlgorithmVersion string
	Kind                        DetectionKind
	Scope                       DetectionScope
	StartSeconds, EndSeconds    int64
	RawStartSeconds             int64
	RawEndSeconds               int64
	AudioScore                  float64
	VisualScore                 float64
	SceneScore                  float64
	TextScore                   float64
	CoverageScore               float64
	PositionScore               float64
	Confidence                  float64
	SupportCount                int
	ComparedCount               int
	Class                       string
	Explanation                 map[string]any
}

// DecideDetection is deliberately conservative: a suggestion needs three
// eligible episodes before it can become an automatic player action.
func DecideDetection(evidence SegmentEvidence, eligibleEpisodes int) DetectionDecision {
	if evidence.Confidence < .75 {
		return DecisionNotFound
	}
	if eligibleEpisodes < 3 {
		return DecisionReview
	}
	visualAvailable := evidence.VisualScore > 0
	if evidence.Confidence >= .99 &&
		evidence.AudioScore >= .985 &&
		evidence.CoverageScore >= .80 &&
		evidence.PositionScore >= .70 &&
		(!visualAvailable || evidence.VisualScore >= .90) {
		return DecisionAutoApply
	}
	return DecisionReview
}
