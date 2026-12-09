package metadata

import (
	"net/http"
	"tecnocable-go/backend/internal/admin/application"
	"time"
)

type responseFreshness struct{ queriedAt, expiresAt string }

func setFreshness(response *http.Response, targets []*responseFreshness) {
	for _, target := range targets {
		target.queriedAt = response.Header.Get("X-Metadata-Fetched-At")
		target.expiresAt = response.Header.Get("X-Metadata-Expires-At")
		if target.queriedAt == "" {
			target.queriedAt = time.Now().UTC().Format(time.RFC3339)
		}
	}
}
func stampCandidates(candidates []application.RatingCandidate, freshness responseFreshness) {
	for i := range candidates {
		candidates[i].QueriedAt = freshness.queriedAt
		candidates[i].ExpiresAt = freshness.expiresAt
	}
}
