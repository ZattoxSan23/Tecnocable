package application

import "testing"

func TestMarkerAnalysisProgressIsActiveUntilTerminalState(t *testing.T) {
	progress := MarkerAnalysisProgress{Status: "RUNNING", Stage: "EXTRACTING_FEATURES"}
	if !progress.Active() {
		t.Fatalf("running analysis must be active: %#v", progress)
	}
	if (MarkerAnalysisProgress{Status: "AUTO_REVIEW", Stage: "COMPLETED"}).Active() {
		t.Fatal("completed review must not be active")
	}
}
