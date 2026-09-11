package http

import (
	"net/http/httptest"
	"strings"
	"testing"

	"tecnocable-go/backend/internal/admin/application"
)

func TestWriteIntroDetectionProgressEventUsesSSEFraming(t *testing.T) {
	response := httptest.NewRecorder()
	err := writeIntroDetectionProgressEvent(response, application.IntroDetectionProgress{
		RunID: "run-1", Status: "RUNNING", Stage: "MAPPING_AUDIO", ProgressPercent: 42,
		CurrentEpisodeID: "episode-1", WindowsCompleted: 12, WindowsTotal: 40,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := response.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("content type=%q", got)
	}
	body := response.Body.String()
	if !strings.Contains(body, "event: intro-detection-progress\n") || !strings.Contains(body, `"run_id":"run-1"`) || !strings.HasSuffix(body, "\n\n") {
		t.Fatalf("invalid SSE body=%q", body)
	}
}

func TestWriteMarkerAnalysisProgressEventUsesSSEFraming(t *testing.T) {
	response := httptest.NewRecorder()
	err := writeMarkerAnalysisProgressEvent(response, application.MarkerAnalysisProgress{
		RunID: "run-v5", Status: "RUNNING", Stage: "VERIFYING", ProgressPercent: 82,
	})
	if err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	if got := response.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("content type=%q", got)
	}
	if !strings.Contains(body, "event: marker-analysis-progress\n") || !strings.Contains(body, `"run_id":"run-v5"`) || !strings.HasSuffix(body, "\n\n") {
		t.Fatalf("invalid SSE body=%q", body)
	}
}
