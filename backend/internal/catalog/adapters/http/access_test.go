package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

// Used by presentation-only tests. The zero access value is intentionally locked.
type ordinaryQueryResolver struct{}

func (ordinaryQueryResolver) Query(_ context.Context, customer, profile, _ string) (application.Query, error) {
	return application.Query{CustomerRef: customer, ProfileID: profile}, nil
}

type accessDependencies struct {
	kind         authdomain.ProfileType
	enabled      bool
	calls        int
	profileCalls int
	err          error
}

func (a *accessDependencies) GetOwned(_ context.Context, customer, id string) (authdomain.Profile, error) {
	a.profileCalls++
	return authdomain.Profile{ID: id, CustomerRef: customer, Type: a.kind, MaturityLevel: profiledomain.Maturity18}, a.err
}
func (a *accessDependencies) GetSettings(context.Context, string) (profiledomain.ParentalSettings, error) {
	return profiledomain.ParentalSettings{PINConfigured: true, AdultContentEnabled: a.enabled}, a.err
}
func (a *accessDependencies) AdultPINConfigured(context.Context, string, string) (bool, error) {
	return true, a.err
}
func (a *accessDependencies) ValidAdultGrant(_ context.Context, customer, profileID, token string) (bool, error) {
	a.calls++
	return customer == "customer-1" && profileID == "00000000-0000-4000-8000-000000000001" && token == "opaque-secret", a.err
}

// This boundary double records the mandatory query passed by the real handlers
// and application services; repository SQL contracts verify row filtering.
type guardedCatalog struct {
	query application.Query
	calls int
}

func (r *guardedCatalog) record(q application.Query) { r.query = q; r.calls++ }
func (r *guardedCatalog) ListAuthorized(_ context.Context, q application.Query) ([]domain.Channel, error) {
	r.record(q)
	return []domain.Channel{}, nil
}
func (r *guardedCatalog) GetAuthorized(_ context.Context, q application.Query, _ string) (domain.Channel, error) {
	r.record(q)
	return domain.Channel{}, r.detailError(q)
}
func (r *guardedCatalog) ListCategories(_ context.Context, q application.Query) ([]domain.Category, error) {
	r.record(q)
	return []domain.Category{}, nil
}
func (r *guardedCatalog) ListMovies(_ context.Context, q application.Query) ([]domain.Movie, error) {
	r.record(q)
	return []domain.Movie{}, nil
}
func (r *guardedCatalog) GetMovie(_ context.Context, q application.Query, _ string) (domain.Movie, error) {
	r.record(q)
	return domain.Movie{}, r.detailError(q)
}
func (r *guardedCatalog) ListTopMovies(_ context.Context, q application.Query, _ int) ([]domain.RankedMovie, error) {
	r.record(q)
	return []domain.RankedMovie{}, nil
}
func (r *guardedCatalog) ListSeries(_ context.Context, q application.Query) ([]domain.Series, error) {
	r.record(q)
	return []domain.Series{}, nil
}
func (r *guardedCatalog) GetSeriesDetail(_ context.Context, q application.Query, _ string) (domain.SeriesDetail, error) {
	r.record(q)
	return domain.SeriesDetail{}, r.detailError(q)
}
func (r *guardedCatalog) GetEpisode(_ context.Context, q application.Query, _ string) (domain.Episode, error) {
	r.record(q)
	return domain.Episode{}, r.detailError(q)
}
func (r *guardedCatalog) GetNextEpisode(_ context.Context, q application.Query, _ string) (domain.Episode, error) {
	r.record(q)
	return domain.Episode{}, r.detailError(q)
}
func (r *guardedCatalog) detailError(q application.Query) error {
	if !q.AdultAccess.Allowed {
		return errors.New("unavailable")
	}
	return nil
}

func TestAllCatalogEndpointsResolveOpaqueGrantOnce(t *testing.T) {
	for _, tc := range []struct {
		name, grant, customer string
		kind                  authdomain.ProfileType
		enabled, allowed      bool
	}{
		{"missing", "", "customer-1", authdomain.ProfileAdult, true, false},
		{"invalid", "invalid", "customer-1", authdomain.ProfileAdult, true, false},
		{"another account", "opaque-secret", "customer-2", authdomain.ProfileAdult, true, false},
		{"disabled", "opaque-secret", "customer-1", authdomain.ProfileAdult, false, false},
		{"kids", "opaque-secret", "customer-1", authdomain.ProfileKids, true, false},
		{"granted", "  opaque-secret  ", "customer-1", authdomain.ProfileAdult, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deps := &accessDependencies{kind: tc.kind, enabled: tc.enabled}
			policy := application.NewAccessPolicy(deps, deps)
			repo := &guardedCatalog{}
			channels := NewHandler(application.NewService(repo), policy)
			movies := NewMovieHandler(application.NewMovieService(repo), policy)
			series := NewSeriesHandler(application.NewSeriesService(repo), policy)
			for _, endpoint := range []struct {
				name    string
				handler http.HandlerFunc
				detail  bool
			}{
				{"channels", channels.List, false}, {"categories", channels.ListCategories, false}, {"channel", channels.Get, true},
				{"movies", movies.List, false}, {"top", movies.Top, false}, {"movie", movies.Get, true},
				{"series", series.List, false}, {"series detail", series.Get, true}, {"episodes", series.GetEpisode, true},
				{"next", series.GetNextEpisode, true}, {"similar", series.Similar, false},
			} {
				t.Run(endpoint.name, func(t *testing.T) {
					deps.calls = 0
					deps.profileCalls = 0
					repo.calls = 0
					request := httptest.NewRequest(http.MethodGet, "/v1/catalog", nil)
					request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
					request.Header.Set("X-Parental-Grant", tc.grant)
					request.Header.Set("Authorization", "Bearer token")
					for _, key := range []string{"channel_id", "movie_id", "series_id", "episode_id"} {
						request.SetPathValue(key, "00000000-0000-4000-8000-000000000002")
					}
					response := httptest.NewRecorder()
					authhttp.RequireAccessToken(accessVerifierStub{customerRef: tc.customer})(endpoint.handler).ServeHTTP(response, request)
					wantStatus := http.StatusOK
					if endpoint.detail && !tc.allowed {
						wantStatus = http.StatusNotFound
					}
					if response.Code != wantStatus {
						t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
					}
					if repo.calls == 0 || deps.profileCalls != 1 || repo.query.AdultAccess.Allowed != tc.allowed || repo.query.CustomerRef != tc.customer || repo.query.ProfileID != request.Header.Get("X-Profile-ID") {
						t.Fatalf("scope=%+v repoCalls=%d profileCalls=%d", repo.query, repo.calls, deps.profileCalls)
					}
					wantValidCalls := 0
					if tc.kind == authdomain.ProfileAdult && tc.enabled && tc.grant != "" {
						wantValidCalls = 1
					}
					if deps.calls != wantValidCalls {
						t.Fatalf("grant calls=%d want=%d", deps.calls, wantValidCalls)
					}
					if strings.Contains(response.Body.String(), "opaque-secret") || response.Header().Get("X-Parental-Grant") != "" {
						t.Fatal("grant exposed")
					}
					if wantStatus == http.StatusNotFound && !strings.Contains(response.Body.String(), "CONTENT_UNAVAILABLE") {
						t.Fatalf("detail exposed wrong error: %s", response.Body.String())
					}
				})
			}
		})
	}
}
