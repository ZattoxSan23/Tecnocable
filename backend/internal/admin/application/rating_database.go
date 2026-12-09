package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"tecnocable-go/backend/internal/admin/domain"
	"time"
)

var ErrRatingPolicyInvalid = errors.New("invalid rating policy")
var ErrRatingPolicyChanged = errors.New("rating policy changed; reload before editing")

type RatingRule struct {
	Provider  string `json:"provider"`
	Country   string `json:"country"`
	System    string `json:"system"`
	MediaType string `json:"media_type"`
	RawRating string `json:"raw_rating"`
	Level     string `json:"level"`
}
type RatingPolicy struct {
	Version         string       `json:"version"`
	PreviousVersion string       `json:"previous_version,omitempty"`
	Reason          string       `json:"reason"`
	CreatedBy       string       `json:"created_by"`
	CreatedAt       time.Time    `json:"created_at"`
	Rules           []RatingRule `json:"rules"`
}
type RatingPolicyStore interface {
	ActiveRatingPolicy(context.Context) (RatingPolicy, error)
	SaveRatingPolicy(context.Context, RatingPolicy) (RatingPolicy, error)
	RecordRatingConflicts(context.Context, string, string, string, []RatingCandidate) error
	HasRatingConflict(context.Context, string, string) (bool, error)
}

func (p RatingPolicy) Validate() error {
	if strings.TrimSpace(p.Version) == "" || len(p.Version) > 100 || strings.TrimSpace(p.Reason) == "" || len(p.Reason) > 2000 || len(p.Rules) == 0 || len(p.Rules) > 1000 {
		return ErrRatingPolicyInvalid
	}
	seen := map[string]bool{}
	for _, r := range p.Rules {
		expected := "TMDB_RELEASE_DATES"
		if r.MediaType == "series" {
			expected = "TMDB_CONTENT_RATINGS"
		}
		if r.Provider == "OMDB" {
			expected = "OMDB_RATED"
		}
		if (r.Provider != "TMDB" && r.Provider != "OMDB") || (r.MediaType != "movie" && r.MediaType != "series") || r.System != expected || len(r.Country) != 2 || r.Country != strings.ToUpper(r.Country) || r.Country[0] < 'A' || r.Country[0] > 'Z' || r.Country[1] < 'A' || r.Country[1] > 'Z' || strings.TrimSpace(r.RawRating) == "" || len(r.RawRating) > 40 || !map[string]bool{"ATP": true, "7+": true, "13+": true, "16+": true, "18+": true}[r.Level] {
			return ErrRatingPolicyInvalid
		}
		key := r.Provider + "|" + r.Country + "|" + r.System + "|" + r.MediaType + "|" + strings.ToUpper(strings.TrimSpace(r.RawRating))
		if seen[key] {
			return ErrRatingPolicyInvalid
		}
		seen[key] = true
	}
	return nil
}
func (p RatingPolicy) Map(candidates []RatingCandidate) []RatingCandidate {
	result := append([]RatingCandidate(nil), candidates...)
	for i := range result {
		c := &result[i]
		c.MappingVersion = p.Version
		c.SuggestedLevel = ""
		for _, r := range p.Rules {
			if c.Provider == r.Provider && c.Country == r.Country && c.System == r.System && c.MediaType == r.MediaType && strings.EqualFold(strings.TrimSpace(c.RawRating), strings.TrimSpace(r.RawRating)) {
				c.SuggestedLevel = r.Level
				break
			}
		}
	}
	return result
}
func RatingEvidenceFingerprint(candidates []RatingCandidate) string {
	evidence := make([]string, 0, len(candidates))
	for _, c := range candidates {
		raw, _ := json.Marshal([]string{c.Provider, c.Country, c.System, c.MediaType, c.RawRating, c.Edition, c.MappingVersion, c.SuggestedLevel})
		evidence = append(evidence, string(raw))
	}
	sort.Strings(evidence)
	raw, _ := json.Marshal(evidence)
	sum := sha256.Sum256(raw)
	return fmt.Sprintf("%x", sum[:])
}
func RatingConflictReason(age string, saved *RatingDecision, candidates []RatingCandidate) string {
	if saved == nil {
		return ""
	}
	if saved.EvidenceFingerprint != "" {
		if saved.EvidenceFingerprint != RatingEvidenceFingerprint(candidates) {
			return "EVIDENCE_CHANGED"
		}
		return ""
	}
	peruLevels := map[string]bool{}
	for _, c := range candidates {
		if c.Country == "PE" {
			peruLevels[c.SuggestedLevel] = true
		}
	}
	if len(peruLevels) > 1 {
		return "PROVIDER_CONFLICT"
	}
	if saved.RawRating == "" { // Manual decisions have no selected provider evidence.
		for _, c := range candidates {
			if c.SuggestedLevel != "" && c.SuggestedLevel != age {
				return "PROVIDER_AGE_DIFFERS"
			}
		}
		resolved := resolveMappedRatings(candidates)
		if resolved != "UNRATED" && resolved != age {
			return "PROVIDER_AGE_DIFFERS"
		}
		return ""
	}
	for _, candidate := range candidates {
		if candidate.Country == saved.Country && candidate.System == saved.System && candidate.RawRating == saved.RawRating && candidate.Edition == saved.Edition {
			if candidate.MappingVersion != saved.MappingVersion && candidate.SuggestedLevel != "" && candidate.SuggestedLevel != age {
				return "MAPPING_CHANGED"
			}
			return ""
		}
	}
	return "EVIDENCE_CHANGED"
}
func (s Service) GetRatingPolicy(ctx context.Context, actor Actor) (RatingPolicy, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return RatingPolicy{}, ErrForbidden
	}
	store, ok := s.repository.(RatingPolicyStore)
	if !ok {
		return RatingPolicy{}, ErrRatingPolicyInvalid
	}
	return store.ActiveRatingPolicy(ctx)
}
func (s Service) UpdateRatingPolicy(ctx context.Context, actor Actor, policy RatingPolicy) (RatingPolicy, error) {
	if actor.Role != domain.RoleSuperAdmin {
		return RatingPolicy{}, ErrForbidden
	}
	if err := policy.Validate(); err != nil {
		return RatingPolicy{}, err
	}
	policy.CreatedBy = actor.ID
	store, ok := s.repository.(RatingPolicyStore)
	if !ok {
		return RatingPolicy{}, ErrRatingPolicyInvalid
	}
	return store.SaveRatingPolicy(ctx, policy)
}
func (s Service) requireNoRatingConflict(ctx context.Context, kind, id string, decision *RatingDecision) error {
	if decision != nil {
		return nil
	}
	if store, ok := s.repository.(RatingPolicyStore); ok {
		conflict, err := store.HasRatingConflict(ctx, kind, id)
		if err != nil {
			return err
		}
		if conflict {
			return ErrRatingReviewRequired
		}
	}
	return nil
}

type policyMetadataProvider struct {
	provider MetadataProvider
	store    RatingPolicyStore
}

func (p policyMetadataProvider) SearchMovie(ctx context.Context, q string) ([]MetadataMovie, error) {
	return p.provider.SearchMovie(ctx, q)
}
func (p policyMetadataProvider) GetMovie(ctx context.Context, id string) (MetadataMovie, error) {
	item, err := p.provider.GetMovie(ctx, id)
	if err != nil {
		return item, err
	}
	policy, err := p.store.ActiveRatingPolicy(ctx)
	if err != nil {
		return MetadataMovie{}, err
	}
	item.RatingCandidates = policy.Map(item.RatingCandidates)
	item.AgeRating = resolveMappedRatings(item.RatingCandidates)
	if item.RatingWarning == "" {
		err = p.store.RecordRatingConflicts(ctx, "movie", item.Provider, item.ProviderID, item.RatingCandidates)
	}
	return item, err
}
func (p policyMetadataProvider) SearchSeries(ctx context.Context, q string) ([]MetadataSeries, error) {
	provider, ok := p.provider.(SeriesMetadataProvider)
	if !ok {
		return nil, errors.New("series provider unavailable")
	}
	return provider.SearchSeries(ctx, q)
}
func (p policyMetadataProvider) GetSeries(ctx context.Context, id string) (MetadataSeries, error) {
	provider, ok := p.provider.(SeriesMetadataProvider)
	if !ok {
		return MetadataSeries{}, errors.New("series provider unavailable")
	}
	item, err := provider.GetSeries(ctx, id)
	if err != nil {
		return item, err
	}
	policy, err := p.store.ActiveRatingPolicy(ctx)
	if err != nil {
		return MetadataSeries{}, err
	}
	item.RatingCandidates = policy.Map(item.RatingCandidates)
	item.AgeRating = resolveMappedRatings(item.RatingCandidates)
	if item.RatingWarning == "" {
		err = p.store.RecordRatingConflicts(ctx, "series", item.Provider, item.ProviderID, item.RatingCandidates)
	}
	return item, err
}

func (s Service) captureManualRatingEvidence(ctx context.Context, kind, id string, decision *RatingDecision) {
	if decision == nil || decision.RawRating != "" {
		return
	}
	if kind == "movie" {
		items, err := s.repository.ListMovies(ctx)
		if err != nil {
			return
		}
		for _, item := range items {
			if item.ID == id && item.MetadataProviderID != "" {
				detail, err := s.metadata.GetMovie(ctx, item.MetadataProviderID)
				if err == nil {
					decision.EvidenceFingerprint = RatingEvidenceFingerprint(detail.RatingCandidates)
				}
				return
			}
		}
	} else {
		items, err := s.repository.ListSeries(ctx)
		if err != nil {
			return
		}
		provider, ok := s.metadata.(SeriesMetadataProvider)
		if !ok {
			return
		}
		for _, item := range items {
			if item.ID == id && item.MetadataProviderID != "" {
				detail, err := provider.GetSeries(ctx, item.MetadataProviderID)
				if err == nil {
					decision.EvidenceFingerprint = RatingEvidenceFingerprint(detail.RatingCandidates)
				}
				return
			}
		}
	}
}
