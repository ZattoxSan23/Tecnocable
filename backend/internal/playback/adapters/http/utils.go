package http

import (
	"encoding/json"
	nethttp "net/http"

	"tecnocable-go/backend/internal/playback/domain"
)

func validUUID(value string) bool { return len(value) == 36 }
func validContentType(value domain.ContentType) bool {
	return value == domain.ContentChannel || value == domain.ContentMovie || value == domain.ContentEpisode
}
func validProgressContentType(value domain.ContentType) bool {
	return value == domain.ContentMovie || value == domain.ContentEpisode
}

func writeError(response nethttp.ResponseWriter, status int, code, message string) {
	writeJSON(response, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
func writeJSON(response nethttp.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
