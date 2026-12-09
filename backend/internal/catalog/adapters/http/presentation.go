package http

import "tecnocable-go/backend/internal/catalog/domain"

func contentAdvisoriesJSON(advisories []string) []string {
	if advisories == nil {
		return []string{}
	}
	return advisories
}

func videoPresentationJSON(presentation domain.VideoPresentation) map[string]any {
	if presentation.Resolution == "" && presentation.DynamicRange == "" {
		return nil
	}
	var resolution, dynamicRange any
	if presentation.Resolution != "" {
		resolution = presentation.Resolution
	}
	if presentation.DynamicRange != "" {
		dynamicRange = presentation.DynamicRange
	}
	return map[string]any{"resolution": resolution, "dynamic_range": dynamicRange}
}
