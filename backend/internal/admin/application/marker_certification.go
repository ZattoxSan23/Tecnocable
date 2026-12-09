package application

import "tecnocable-go/backend/internal/admin/domain"

// MarkerCertificationAudit is intentionally the compact Admin view. Raw media
// and source URLs stay inside the analyzer and never travel to the browser.
type MarkerCertificationAudit struct {
	Kind                 domain.DetectionKind             `json:"kind"`
	Status               domain.MarkerCertificationStatus `json:"status"`
	Locked               bool                             `json:"locked"`
	PredictedStartMillis int64                            `json:"predicted_start_millis"`
	PredictedEndMillis   int64                            `json:"predicted_end_millis"`
	PublishedStartMillis int64                            `json:"published_start_millis"`
	PublishedEndMillis   int64                            `json:"published_end_millis"`
	ExistenceConfidence  float64                          `json:"existence_confidence"`
	BoundaryConfidence   float64                          `json:"boundary_confidence"`
	Reason               string                           `json:"reason"`
	Evidence             map[string]any                   `json:"evidence"`
}

type MarkerReviewAction string

const (
	MarkerReviewConfirm MarkerReviewAction = "CONFIRM"
	MarkerReviewCorrect MarkerReviewAction = "CORRECT"
	MarkerReviewReject  MarkerReviewAction = "REJECT"
)

type MarkerCertificationReviewCommand struct {
	Kind        domain.DetectionKind `json:"kind"`
	Action      MarkerReviewAction   `json:"action"`
	StartMillis int64                `json:"start_millis,omitempty"`
	EndMillis   int64                `json:"end_millis,omitempty"`
}

type MarkerCertificationReview struct {
	ActorID string
	Command MarkerCertificationReviewCommand
}
