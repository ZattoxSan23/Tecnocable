package intro

import (
	"context"
	"time"

	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/admin/domain"
)

// FeatureExtractor builds the reusable first V5 artifact. The initial pass
// intentionally uses timestamped audio windows already proven in production;
// visual/OCR passes can enrich the same artifact without fetching the whole
// video again for each detector.
type FeatureExtractor struct {
	Timeout     time.Duration
	HostAliases map[string]string
	Profile     domain.AnalysisProfile
}

func (extractor FeatureExtractor) ExtractFeatures(ctx context.Context, request application.MediaFeatureRequest, progress func(application.MediaFeatureProgress)) (application.MediaFeatureSet, error) {
	mapExtractor := ChromaprintExtractor{Timeout: extractor.Timeout, HostAliases: extractor.HostAliases}
	segmentMap, err := mapExtractor.ExtractMapWithProgress(ctx, request.ContentID, request.Source, extractor.Profile, func(update application.SegmentMapProgress) {
		if progress != nil {
			progress(application.MediaFeatureProgress{ContentID: request.ContentID, Stage: "AUDIO_FINGERPRINT", UnitsCompleted: update.WindowsCompleted, UnitsTotal: update.WindowsTotal})
		}
	})
	if err != nil {
		return application.MediaFeatureSet{}, err
	}
	return featureSetFromSegmentMap(request, segmentMap), nil
}

func featureSetFromSegmentMap(request application.MediaFeatureRequest, segmentMap domain.EpisodeSegmentMap) application.MediaFeatureSet {
	features := application.MediaFeatureSet{
		ContentID:       request.ContentID,
		DurationMillis:  segmentMap.DurationSeconds * 1000,
		AnalyzerVersion: request.AnalyzerVersion,
		Audio:           make([]application.AudioFeatureWindow, 0, len(segmentMap.Segments)),
	}
	for _, segment := range segmentMap.Segments {
		values := append([]uint32(nil), segment.Values...)
		features.Audio = append(features.Audio, application.AudioFeatureWindow{
			StartMillis: segment.StartSeconds * 1000,
			EndMillis:   (segment.StartSeconds + segment.DurationSeconds) * 1000,
			Fingerprint: values,
		})
	}
	return features
}
