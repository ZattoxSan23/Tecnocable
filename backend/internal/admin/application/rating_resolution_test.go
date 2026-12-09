package application

import (
	"errors"
	"testing"
)

func TestResolveRatingCandidates(t *testing.T) {
	tests := []struct {
		name       string
		candidates []RatingCandidate
		want       string
	}{
		{"recognized Peru", []RatingCandidate{{Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", RawRating: "13+", MediaType: "movie"}}, "13+"},
		{"foreign US rating converts", []RatingCandidate{{Provider: "TMDB", Country: "US", System: "TMDB_RELEASE_DATES", RawRating: "R", MediaType: "movie"}}, "18+"},
		{"foreign family labels convert", []RatingCandidate{{Provider: "TMDB", Country: "AR", System: "TMDB_RELEASE_DATES", RawRating: "ATP", MediaType: "movie"}, {Provider: "TMDB", Country: "US", System: "TMDB_RELEASE_DATES", RawRating: "G", MediaType: "movie"}}, "ATP"},
		{"most restrictive foreign age wins", []RatingCandidate{{Provider: "TMDB", Country: "US", System: "TMDB_RELEASE_DATES", RawRating: "PG", MediaType: "movie"}, {Provider: "TMDB", Country: "GB", System: "TMDB_RELEASE_DATES", RawRating: "15", MediaType: "movie"}}, "16+"},
		{"Peru takes priority over foreign", []RatingCandidate{{Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", RawRating: "7+", MediaType: "movie"}, {Provider: "TMDB", Country: "US", System: "TMDB_RELEASE_DATES", RawRating: "R", MediaType: "movie"}}, "7+"},
		{"unknown foreign label needs review", []RatingCandidate{{Provider: "TMDB", Country: "US", System: "TMDB_RELEASE_DATES", RawRating: "UNKNOWN", MediaType: "movie"}, {Provider: "TMDB", Country: "GB", System: "TMDB_RELEASE_DATES", RawRating: "U", MediaType: "movie"}}, "UNRATED"},
		{"unknown Peru stays unverified", []RatingCandidate{{Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", RawRating: "XYZ", MediaType: "movie"}}, "UNRATED"},
		{"conflicting Peru editions need review", []RatingCandidate{{Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", RawRating: "13+", MediaType: "movie"}, {Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", RawRating: "18+", MediaType: "movie"}}, "UNRATED"},
		{"unknown Peru edition blocks recognized Peru edition", []RatingCandidate{{Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", RawRating: "13+", MediaType: "movie"}, {Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", RawRating: "UNKNOWN", MediaType: "movie"}}, "UNRATED"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveRatingCandidates(tc.candidates)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestForeignRatingMapping(t *testing.T) {
	for _, tc := range []struct{ country, raw, media, want string }{
		{"MX", "12", "movie", "13+"}, {"GB", "15", "movie", "16+"},
		{"US", "R", "movie", "18+"}, {"US", "PG", "movie", "13+"}, {"US", "G", "movie", "ATP"},
		{"US", "TV-MA", "series", "18+"}, {"US", "TV-Y7", "series", "7+"},
		{"MX", "A", "movie", "ATP"}, {"AR", "ATP", "movie", "ATP"}, {"GB", "U", "movie", "ATP"},
		{"ES", "18", "series", "18+"},
	} {
		system := "TMDB_RELEASE_DATES"
		if tc.media == "series" {
			system = "TMDB_CONTENT_RATINGS"
		}
		candidate := MapRatingCandidate(RatingCandidate{Provider: "TMDB", Country: tc.country, System: system, RawRating: tc.raw, MediaType: tc.media})
		if candidate.SuggestedLevel != tc.want {
			t.Errorf("%s/%s: got %q, want %q", tc.country, tc.raw, candidate.SuggestedLevel, tc.want)
		}
	}
}

func TestForeignMappingDoesNotGuessUnknownCountryOrSystem(t *testing.T) {
	for _, candidate := range []RatingCandidate{
		{Provider: "TMDB", Country: "ZZ", System: "TMDB_RELEASE_DATES", RawRating: "12", MediaType: "movie"},
		{Provider: "OMDB", Country: "US", System: "OMDB_RATED", RawRating: "18", MediaType: "movie"},
		{Provider: "TMDB", Country: "MX", System: "UNKNOWN", RawRating: "12", MediaType: "movie"},
	} {
		if mapped := MapRatingCandidate(candidate); mapped.SuggestedLevel != "" {
			t.Fatalf("unexpected suggestion for %#v: %q", candidate, mapped.SuggestedLevel)
		}
	}
}

func TestConfirmRatingRequiresCandidateAndReviewReason(t *testing.T) {
	candidate := MapRatingCandidate(RatingCandidate{Provider: "TMDB", Country: "MX", RawRating: "12", MediaType: "movie", Reference: "https://www.themoviedb.org/movie/42/releases"})
	result, err := ConfirmRatingCandidate([]RatingCandidate{candidate}, candidate, "13+", "Equivalencia conservadora", "editor-1")
	if err != nil || result.Source != "EDITORIAL_VERIFIED" || result.Country != "MX" || result.RawRating != "12" || result.ReviewedBy != "editor-1" {
		t.Fatalf("result=%#v err=%v", result, err)
	}
	if _, err := ConfirmRatingCandidate([]RatingCandidate{candidate}, candidate, "13+", "", "editor-1"); err == nil {
		t.Fatal("empty reason accepted")
	}
	forged := candidate
	forged.RawRating = "ATP"
	if _, err := ConfirmRatingCandidate([]RatingCandidate{candidate}, forged, "ATP", "review", "editor-1"); !errors.Is(err, ErrRatingCandidateStale) {
		t.Fatalf("forged candidate error=%v, want stale candidate", err)
	}
}

func TestConfirmManualRatingRequiresReasonAndReviewer(t *testing.T) {
	if _, err := ConfirmManualRating("13+", "", "editor-1"); err == nil {
		t.Fatal("manual age without reason accepted")
	}
	if _, err := ConfirmManualRating("13+", "Revisión de la edición", ""); err == nil {
		t.Fatal("manual age without reviewer accepted")
	}
	decision, err := ConfirmManualRating("13+", "Revisión de la edición", "editor-1")
	if err != nil || decision.Source != "EDITORIAL_VERIFIED" || decision.ReviewReason != "Revisión de la edición" || decision.ReviewedBy != "editor-1" || decision.VerifiedAt == nil {
		t.Fatalf("decision=%#v err=%v", decision, err)
	}
}
