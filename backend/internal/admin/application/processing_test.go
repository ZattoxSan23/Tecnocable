package application

import "testing"

func TestNormalizeProgressKeepsExecutionProgressSafe(t *testing.T) {
	previous := ProgressUpdate{Percent: 62}
	unitsTotal := int64(4)
	totalSeconds := int64(-1)
	estimatedRemaining := int64(-1)

	actual := NormalizeProgress(previous, ProgressUpdate{
		Percent:            120,
		UnitsCompleted:     5,
		UnitsTotal:         &unitsTotal,
		TotalSeconds:       &totalSeconds,
		EstimatedRemaining: &estimatedRemaining,
	})

	if actual.Percent != 99 {
		t.Fatalf("Percent = %d, want 99", actual.Percent)
	}
	if actual.UnitsTotal != nil {
		t.Fatalf("UnitsTotal = %d, want nil for an inconsistent total", *actual.UnitsTotal)
	}
	if actual.TotalSeconds != nil || actual.EstimatedRemaining != nil {
		t.Fatalf("unknown durations were not cleared: total=%v remaining=%v", actual.TotalSeconds, actual.EstimatedRemaining)
	}

	actual = NormalizeProgress(actual, ProgressUpdate{Percent: 10})
	if actual.Percent != 99 {
		t.Fatalf("Percent regressed to %d, want 99", actual.Percent)
	}
}

func TestProgressUpdateUsesExplicitProcessingStage(t *testing.T) {
	update := ProgressUpdate{Stage: ProcessingStageGeneratingPreviews}
	item := ProcessingItem{Stage: update.Stage}
	var stage ProcessingStage = item.Stage

	if stage != ProcessingStageGeneratingPreviews {
		t.Fatalf("Stage = %q, want %q", stage, ProcessingStageGeneratingPreviews)
	}
}
