package application

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// The checked-in policy is editable and auditable through version control. Its
// content digest makes every deployed mapping distinguishable in saved evidence.
//
//go:embed rating_policy.json
var ratingPolicyFiles embed.FS
var ratingPolicy = loadRatingPolicy()
var RatingMappingVersion = ratingPolicy.Version

type ratingMappingPolicy struct {
	Version string `json:"version"`
	Rules   []struct {
		Provider  string            `json:"provider"`
		Country   string            `json:"country"`
		System    string            `json:"system"`
		MediaType string            `json:"media_type"`
		Labels    map[string]string `json:"labels"`
	} `json:"rules"`
}

func loadRatingPolicy() ratingMappingPolicy {
	data, err := ratingPolicyFiles.ReadFile("rating_policy.json")
	if err != nil {
		panic(err)
	}
	var policy ratingMappingPolicy
	if err = json.Unmarshal(data, &policy); err != nil {
		panic(err)
	}
	if policy.Version == "" || len(policy.Rules) == 0 {
		panic("invalid rating mapping policy")
	}
	for _, rule := range policy.Rules {
		for _, level := range rule.Labels {
			if !validAgeRating(level) {
				panic("invalid rating mapping level")
			}
		}
	}
	digest := sha256.Sum256(data)
	policy.Version = fmt.Sprintf("%s-%x", policy.Version, digest[:6])
	return policy
}

var ErrRatingReviewRequired = errors.New("rating review requires a valid age, reason and reviewer")
var ErrRatingCandidateStale = errors.New("rating candidate no longer matches provider detail")

// RatingCandidate keeps the source's certification separate from Tecnocable's age level.
type RatingCandidate struct {
	QueriedAt      string `json:"queried_at,omitempty"`
	ExpiresAt      string `json:"expires_at,omitempty"`
	Provider       string `json:"provider"`
	Country        string `json:"country"`
	System         string `json:"system"`
	RawRating      string `json:"raw_rating"`
	SuggestedLevel string `json:"suggested_level,omitempty"`
	MappingVersion string `json:"mapping_version"`
	MediaType      string `json:"media_type"`
	Reference      string `json:"reference"`
	Edition        string `json:"edition,omitempty"`
}

type RatingDecision struct {
	EvidenceFingerprint string     `json:"evidence_fingerprint,omitempty"`
	QueriedAt           string     `json:"queried_at,omitempty"`
	Edition             string     `json:"edition,omitempty"`
	Source              string     `json:"source"`
	Country             string     `json:"country,omitempty"`
	RawRating           string     `json:"raw_rating,omitempty"`
	System              string     `json:"system,omitempty"`
	MappingVersion      string     `json:"mapping_version,omitempty"`
	Reference           string     `json:"reference,omitempty"`
	ReviewReason        string     `json:"review_reason,omitempty"`
	ReviewedBy          string     `json:"reviewed_by,omitempty"`
	VerifiedAt          *time.Time `json:"verified_at,omitempty"`
}

func ConfirmManualRating(level, reason, reviewer string) (RatingDecision, error) {
	if !validAgeRating(level) || strings.TrimSpace(reason) == "" || strings.TrimSpace(reviewer) == "" {
		return RatingDecision{}, ErrRatingReviewRequired
	}
	now := time.Now().UTC()
	return RatingDecision{Source: "EDITORIAL_VERIFIED", System: "TECNOCABLE_EDITORIAL", MappingVersion: RatingMappingVersion, ReviewReason: strings.TrimSpace(reason), ReviewedBy: reviewer, VerifiedAt: &now}, nil
}

// ConfirmRatingCandidate checks the current provider detail, so a submitted
// country or raw label cannot be substituted by the browser.
func ConfirmRatingCandidate(available []RatingCandidate, selected RatingCandidate, level, reason, reviewer string) (RatingDecision, error) {
	if !validAgeRating(level) || strings.TrimSpace(reason) == "" || strings.TrimSpace(reviewer) == "" {
		return RatingDecision{}, ErrRatingReviewRequired
	}
	for _, original := range available {
		candidate := original
		if candidate.System != selected.System || candidate.MappingVersion != selected.MappingVersion || candidate.Provider != selected.Provider || candidate.Country != selected.Country || candidate.RawRating != selected.RawRating || candidate.MediaType != selected.MediaType || candidate.Reference != selected.Reference || candidate.Edition != selected.Edition {
			continue
		}
		now := time.Now().UTC()
		return RatingDecision{EvidenceFingerprint: RatingEvidenceFingerprint(available), Source: "EDITORIAL_VERIFIED", Country: candidate.Country, RawRating: candidate.RawRating, System: candidate.System, MappingVersion: candidate.MappingVersion, Reference: candidate.Reference, QueriedAt: candidate.QueriedAt, Edition: candidate.Edition, ReviewReason: strings.TrimSpace(reason), ReviewedBy: reviewer, VerifiedAt: &now}, nil
	}
	return RatingDecision{}, ErrRatingCandidateStale
}

// MapRatingCandidate applies Tecnocable's versioned, country-specific age policy.
// A foreign suggestion remains an internal approximation, not a PE certification.
func MapRatingCandidate(candidate RatingCandidate) RatingCandidate {
	candidate.Country = strings.ToUpper(strings.TrimSpace(candidate.Country))
	candidate.RawRating = strings.TrimSpace(candidate.RawRating)
	candidate.MappingVersion = RatingMappingVersion
	candidate.SuggestedLevel = ""
	raw := strings.ToUpper(candidate.RawRating)
	for _, rule := range ratingPolicy.Rules {
		if candidate.Provider == rule.Provider && candidate.Country == rule.Country && candidate.System == rule.System && candidate.MediaType == rule.MediaType {
			candidate.SuggestedLevel = rule.Labels[raw]
			break
		}
	}
	return candidate
}

// ResolveRatingCandidates prefers unambiguous PE evidence. If PE is absent, it
// uses the most restrictive recognized foreign rating from configured countries.
func ResolveRatingCandidates(candidates []RatingCandidate) string {
	mapped := make([]RatingCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		mapped = append(mapped, MapRatingCandidate(candidate))
	}
	return resolveMappedRatings(mapped)
}
func resolveMappedRatings(candidates []RatingCandidate) string {
	selected, ok := selectMappedRating(candidates)
	if !ok {
		return "UNRATED"
	}
	return selected.SuggestedLevel
}

func selectMappedRating(candidates []RatingCandidate) (RatingCandidate, bool) {
	var peru RatingCandidate
	peruSeen := false
	for _, original := range candidates {
		candidate := original
		if candidate.Country != "PE" {
			continue
		}
		peruSeen = true
		if candidate.SuggestedLevel == "" {
			return RatingCandidate{}, false
		}
		if peru.SuggestedLevel != "" && peru.SuggestedLevel != candidate.SuggestedLevel {
			return RatingCandidate{}, false
		}
		peru = candidate
	}
	if peruSeen {
		return peru, true
	}
	priority := map[string]int{"MX": 0, "AR": 1, "ES": 2, "GB": 3, "US": 4}
	levelRank := map[string]int{"ATP": 0, "7+": 1, "13+": 2, "16+": 3, "18+": 4}
	var chosen RatingCandidate
	found := false
	for _, candidate := range candidates {
		countryRank, supported := priority[candidate.Country]
		if candidate.Provider != "TMDB" || !supported {
			continue
		}
		rank, recognized := levelRank[candidate.SuggestedLevel]
		if !recognized {
			return RatingCandidate{}, false
		}
		chosenRank := levelRank[chosen.SuggestedLevel]
		chosenCountryRank := priority[chosen.Country]
		if !found || rank > chosenRank || (rank == chosenRank && (countryRank < chosenCountryRank || (countryRank == chosenCountryRank && candidate.RawRating < chosen.RawRating))) {
			chosen = candidate
			found = true
		}
	}
	return chosen, found
}
