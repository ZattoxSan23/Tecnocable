package application

import (
	"context"
	"tecnocable-go/backend/internal/admin/domain"
	"testing"
)

func TestDatabasePolicyControlsAutomaticForeignConversion(t *testing.T) {
	p := RatingPolicy{Version: "policy-2", Rules: []RatingRule{{Provider: "TMDB", Country: "GB", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "15", Level: "18+"}}}
	candidates := p.Map([]RatingCandidate{{Provider: "TMDB", Country: "GB", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "15"}})
	if candidates[0].SuggestedLevel != "18+" || candidates[0].MappingVersion != "policy-2" {
		t.Fatalf("%+v", candidates)
	}
	if resolveMappedRatings(candidates) != "18+" {
		t.Fatal("database override did not control foreign conversion")
	}
	decision, err := ConfirmRatingCandidate(candidates, candidates[0], "18+", "Reviewed", "editor")
	if err != nil || decision.MappingVersion != "policy-2" {
		t.Fatalf("decision=%+v err=%v", decision, err)
	}
}
func TestRatingConflictPreservesExplicitOverrideUntilEvidenceChanges(t *testing.T) {
	saved := &RatingDecision{Country: "GB", System: "TMDB_RELEASE_DATES", RawRating: "15", Edition: "2020", MappingVersion: "v1"}
	candidates := []RatingCandidate{{Country: "GB", System: "TMDB_RELEASE_DATES", RawRating: "15", Edition: "2020", MappingVersion: "v1", SuggestedLevel: "16+"}}
	if RatingConflictReason("18+", saved, candidates) != "" {
		t.Fatal("explicit editorial override treated as conflict")
	}
	candidates[0].RawRating = "18"
	if RatingConflictReason("18+", saved, candidates) == "" {
		t.Fatal("changed evidence not detected")
	}
	candidates[0].RawRating = "15"
	candidates[0].MappingVersion = "v2"
	if RatingConflictReason("18+", saved, candidates) == "" {
		t.Fatal("changed mapping not detected")
	}
}

func TestRatingEvidenceSetChangeReopensEvenWithOriginalCandidate(t *testing.T) {
	candidates := []RatingCandidate{{Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "ATP", SuggestedLevel: "ATP", MappingVersion: "v1"}}
	saved := &RatingDecision{RawRating: "ATP", Country: "PE", System: "TMDB_RELEASE_DATES", MappingVersion: "v1", EvidenceFingerprint: RatingEvidenceFingerprint(candidates)}
	candidates = append(candidates, RatingCandidate{Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "18+", SuggestedLevel: "18+", MappingVersion: "v1"})
	if RatingConflictReason("ATP", saved, candidates) == "" {
		t.Fatal("new contradictory edition ignored")
	}
	saved.EvidenceFingerprint = RatingEvidenceFingerprint(candidates)
	if RatingConflictReason("ATP", saved, candidates) != "" {
		t.Fatal("reviewed conflict reopened without a change")
	}
}

type policyRepositorySpy struct {
	*repositorySpy
	policy       RatingPolicy
	conflict     bool
	saved        bool
	observations int
}

func (r *policyRepositorySpy) ActiveRatingPolicy(context.Context) (RatingPolicy, error) {
	return r.policy, nil
}
func (r *policyRepositorySpy) SaveRatingPolicy(_ context.Context, p RatingPolicy) (RatingPolicy, error) {
	r.saved = true
	r.policy = p
	return p, nil
}
func (r *policyRepositorySpy) HasRatingConflict(context.Context, string, string) (bool, error) {
	return r.conflict, nil
}
func (r *policyRepositorySpy) RecordRatingConflicts(context.Context, string, string, string, []RatingCandidate) error {
	r.observations++
	return nil
}
func TestPolicyRequiresSuperAdminAndRecordsAuthenticatedActor(t *testing.T) {
	r := &policyRepositorySpy{repositorySpy: &repositorySpy{}}
	s := NewService(r, metadataStub{})
	p := RatingPolicy{Version: "v2", PreviousVersion: "v1", Reason: "Review", CreatedBy: "forged", Rules: []RatingRule{{Provider: "TMDB", Country: "GB", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "15", Level: "16+"}}}
	if _, err := s.UpdateRatingPolicy(context.Background(), Actor{ID: "manager", Role: domain.RoleContentManager}, p); err != ErrForbidden || r.saved {
		t.Fatalf("unauthorized update=%v", err)
	}
	saved, err := s.UpdateRatingPolicy(context.Background(), Actor{ID: "admin", Role: domain.RoleSuperAdmin}, p)
	if err != nil || saved.CreatedBy != "admin" {
		t.Fatalf("saved=%+v err=%v", saved, err)
	}
}
func TestPersistentConflictBlocksPublicationWithoutNewReview(t *testing.T) {
	r := &policyRepositorySpy{repositorySpy: &repositorySpy{}, conflict: true}
	s := NewService(r, metadataStub{})
	if err := s.requireNoRatingConflict(context.Background(), "movie", "id", nil); err != ErrRatingReviewRequired {
		t.Fatalf("err=%v", err)
	}
	if err := s.requireNoRatingConflict(context.Background(), "movie", "id", &RatingDecision{ReviewedBy: "editor"}); err != nil {
		t.Fatal(err)
	}
}
func TestIncompleteProviderEvidenceDoesNotOpenConflict(t *testing.T) {
	r := &policyRepositorySpy{repositorySpy: &repositorySpy{}, policy: RatingPolicy{Version: "v1"}}
	s := NewService(r, metadataStub{movie: MetadataMovie{Provider: "TMDB", ProviderID: "42", RatingWarning: "OMDb unavailable"}})
	if _, err := s.GetMovieMetadata(context.Background(), Actor{Role: domain.RoleSuperAdmin}, "42"); err != nil {
		t.Fatal(err)
	}
	if r.observations != 0 {
		t.Fatal("partial provider failure reopened editorial review")
	}
}

func TestPolicyRejectsNoncanonicalLevelsAndDuplicateRules(t *testing.T) {
	rule := RatingRule{Provider: "TMDB", Country: "GB", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "15", Level: "+16"}
	policy := RatingPolicy{Version: "v2", Reason: "Review", Rules: []RatingRule{rule}}
	if policy.Validate() != ErrRatingPolicyInvalid {
		t.Fatal("noncanonical DB level accepted")
	}
	rule.Level = "16+"
	policy.Rules = []RatingRule{rule, rule}
	if policy.Validate() != ErrRatingPolicyInvalid {
		t.Fatal("duplicate rule accepted")
	}
}
