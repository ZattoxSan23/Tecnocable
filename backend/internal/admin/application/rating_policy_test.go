package application

import "testing"

func TestMappingPolicyIsVersionedAndClearsUntrustedSuggestions(t *testing.T) {
	candidate := MapRatingCandidate(RatingCandidate{Provider: "OTHER", Country: "ZZ", RawRating: "unknown", SuggestedLevel: "ATP"})
	if candidate.SuggestedLevel != "" {
		t.Fatal("untrusted suggestion survived mapping")
	}
	if candidate.MappingVersion == "" {
		t.Fatal("missing policy version")
	}
}
func TestConfirmedRatingRetainsEdition(t *testing.T) {
	candidate := MapRatingCandidate(RatingCandidate{Provider: "TMDB", Country: "GB", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "15", Edition: "2024-01-01", Reference: "https://example.test/movie/1"})
	decision, err := ConfirmRatingCandidate([]RatingCandidate{candidate}, candidate, "16+", "Verified edition", "editor")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Edition != candidate.Edition {
		t.Fatalf("edition lost: %+v", decision)
	}
}
