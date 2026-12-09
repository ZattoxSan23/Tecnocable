package http

import (
	"context"
	"net/http"
)

type trailerFlagKey struct{}

// TrailerYouTubeEnabled controls catalog exposure independently of VOD processing.
func TrailerYouTubeEnabled(enabled bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), trailerFlagKey{}, enabled)))
	})
}

func youtubeEnabled(r *http.Request) bool {
	enabled, configured := r.Context().Value(trailerFlagKey{}).(bool)
	return configured && enabled
}

func requestTrailerPayload(r *http.Request, raw *string) (map[string]any, *string) {
	typed, legacy := trailerPayload(raw)
	if typed != nil && typed["provider"] == "YOUTUBE" && !youtubeEnabled(r) {
		return map[string]any{"provider": "YOUTUBE", "status": "DISABLED", "url": "", "video_id": ""}, nil
	}
	return typed, legacy
}
