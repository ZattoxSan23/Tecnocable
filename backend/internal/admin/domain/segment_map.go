package domain

import "math"

type AnalysisProfile struct {
	ScanStrideSeconds   int64
	DenseOpeningSeconds int64
	DenseEndingSeconds  int64
	SampleSeconds       int64
	MaximumWindows      int
}

type AnalysisWindow struct {
	StartSeconds    int64
	DurationSeconds int64
	Zone            string
}

const (
	AnalysisZoneOpening = "OPENING"
	AnalysisZoneMiddle  = "MIDDLE"
	AnalysisZoneEnding  = "ENDING"
)

// BuildAnalysisWindows makes late intros discoverable without decoding an
// entire episode. Opening and ending are sampled densely; the middle receives
// evenly distributed probes within the configured processing budget.
func BuildAnalysisWindows(durationSeconds int64, profile AnalysisProfile) []AnalysisWindow {
	if durationSeconds <= 0 {
		return nil
	}
	if profile.ScanStrideSeconds <= 0 {
		profile.ScanStrideSeconds = 45
	}
	if profile.DenseOpeningSeconds <= 0 {
		profile.DenseOpeningSeconds = 720
	}
	if profile.DenseEndingSeconds <= 0 {
		profile.DenseEndingSeconds = 720
	}
	if profile.SampleSeconds <= 0 {
		profile.SampleSeconds = 24
	}
	if profile.MaximumWindows <= 0 {
		profile.MaximumWindows = 160
	}

	openingEnd := min(durationSeconds, profile.DenseOpeningSeconds)
	endingStart := max(int64(0), durationSeconds-profile.DenseEndingSeconds)
	windows := make([]AnalysisWindow, 0, profile.MaximumWindows)
	seen := make(map[int64]struct{}, profile.MaximumWindows)
	add := func(start, end int64, zone string) {
		if start < 0 || start >= durationSeconds || len(windows) >= profile.MaximumWindows {
			return
		}
		if _, exists := seen[start]; exists {
			return
		}
		windowEnd := min(durationSeconds, end)
		if windowEnd <= start {
			return
		}
		seen[start] = struct{}{}
		windows = append(windows, AnalysisWindow{StartSeconds: start, DurationSeconds: windowEnd - start, Zone: zone})
	}
	addRange := func(start, end, stride int64, zone string) {
		for offset := start; offset < end && len(windows) < profile.MaximumWindows; offset += stride {
			add(offset, offset+profile.SampleSeconds, zone)
		}
	}

	addRange(0, openingEnd, profile.SampleSeconds, AnalysisZoneOpening)
	if endingStart > openingEnd && len(windows) < profile.MaximumWindows {
		available := profile.MaximumWindows - len(windows)
		middleLength := endingStart - openingEnd
		stride := profile.ScanStrideSeconds
		if required := int64(math.Ceil(float64(middleLength) / float64(max(1, available)))); required > stride {
			stride = required
		}
		addRange(openingEnd, endingStart, stride, AnalysisZoneMiddle)
	}
	addRange(endingStart, durationSeconds, profile.SampleSeconds, AnalysisZoneEnding)
	return windows
}
