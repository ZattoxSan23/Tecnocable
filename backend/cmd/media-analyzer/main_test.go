package main

import (
	"testing"

	"tecnocable-go/backend/internal/platform/config"
)

func TestIntroDetectionWorkerOptionsHonorsV4AutoApplySetting(t *testing.T) {
	options := introDetectionWorkerOptions(config.Config{
		IntroDetectionMinimumSeconds:       12,
		IntroDetectionMaximumSeconds:       180,
		IntroDetectionAnalysisSeconds:      7_200,
		IntroDetectionCoveragePercent:      75,
		IntroDetectionMaximumBitDifference: 8,
		IntroDetectionConfidencePercent:    99,
		IntroScanStrideSeconds:             45,
		IntroDenseOpeningSeconds:           720,
		IntroDenseEndingSeconds:            720,
		IntroSampleSeconds:                 24,
		IntroMaximumWindowsPerEpisode:      160,
		IntroV4AutoApplyEnabled:            true,
	})
	if !options.AutoApplyEnabled {
		t.Fatal("V4 analyzer must honor the explicit auto-apply setting")
	}
	if options.MinimumDurationSeconds != 12 || options.AnalysisProfile.MaximumWindows != 160 {
		t.Fatalf("options=%+v", options)
	}
}
