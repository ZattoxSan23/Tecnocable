package application

import "time"

// MarkerAnalysisProgress is the public, safe progress contract for the V5
// analyzer. It never exposes a source URL, raw OCR, or audio artifacts.
type MarkerAnalysisProgress struct {
	ID              string    `json:"id,omitempty"`
	Status          string    `json:"status"`
	Stage           string    `json:"stage"`
	ProgressPercent int       `json:"progress_percent"`
	RunID           string    `json:"run_id,omitempty"`
	Message         string    `json:"message,omitempty"`
	SafeError       string    `json:"safe_error,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`
}

func (progress MarkerAnalysisProgress) Active() bool {
	return progress.Status == "PENDING" || progress.Status == "RUNNING"
}
