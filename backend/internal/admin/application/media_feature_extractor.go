package application

import "context"

// MediaFeatureExtractor is the application port used only by media-analyzer.
// Its implementation may use FFmpeg, OCR or models, but callers receive a
// bounded, serializable feature set rather than decoded media.
type MediaFeatureExtractor interface {
	ExtractFeatures(context.Context, MediaFeatureRequest, func(MediaFeatureProgress)) (MediaFeatureSet, error)
}

type MediaFeatureRequest struct {
	ContentID         string
	ContentType       string
	Source            PlaybackSource
	SourceFingerprint string
	AnalyzerVersion   string
}

type MediaFeatureProgress struct {
	ContentID      string
	Stage          string
	UnitsCompleted int
	UnitsTotal     int
}

type MediaFeatureSet struct {
	ContentID       string
	DurationMillis  int64
	AnalyzerVersion string
	Audio           []AudioFeatureWindow
	Scenes          []SceneFeatureWindow
	Visual          []VisualFeatureWindow
	Text            []TextFeatureWindow
}

type AudioFeatureWindow struct {
	StartMillis        int64
	EndMillis          int64
	Fingerprint        []uint32
	SpeechProbability  float64
	MusicProbability   float64
	SilenceProbability float64
}

type SceneFeatureWindow struct {
	StartMillis int64
	EndMillis   int64
	ChangeScore float64
	MotionScore float64
}

type VisualFeatureWindow struct {
	StartMillis int64
	EndMillis   int64
	Embedding   []float32
	Brightness  float64
	MotionScore float64
}

type TextFeatureWindow struct {
	StartMillis int64
	EndMillis   int64
	Text        string
	Confidence  float64
	Density     float64
	UpwardFlow  float64
}

func (features MediaFeatureSet) Valid() bool {
	if features.ContentID == "" || features.DurationMillis <= 0 || features.AnalyzerVersion == "" {
		return false
	}
	for _, window := range features.Audio {
		if !validFeatureWindow(window.StartMillis, window.EndMillis, features.DurationMillis) || !validProbability(window.SpeechProbability) || !validProbability(window.MusicProbability) || !validProbability(window.SilenceProbability) {
			return false
		}
	}
	for _, window := range features.Scenes {
		if !validFeatureWindow(window.StartMillis, window.EndMillis, features.DurationMillis) || !validProbability(window.ChangeScore) || !validProbability(window.MotionScore) {
			return false
		}
	}
	for _, window := range features.Visual {
		if !validFeatureWindow(window.StartMillis, window.EndMillis, features.DurationMillis) || !validProbability(window.Brightness) || !validProbability(window.MotionScore) {
			return false
		}
	}
	for _, window := range features.Text {
		if !validFeatureWindow(window.StartMillis, window.EndMillis, features.DurationMillis) || !validProbability(window.Confidence) || !validProbability(window.Density) || !validProbability(window.UpwardFlow) {
			return false
		}
	}
	return true
}

func validFeatureWindow(start, end, duration int64) bool {
	return start >= 0 && end > start && end <= duration
}

func validProbability(value float64) bool {
	return value >= 0 && value <= 1
}
