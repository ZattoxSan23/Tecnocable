package application

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
)

type adultRepositorySpy struct {
	repositorySpy
	adult     map[string]bool
	lookupErr error
}

func (spy *adultRepositorySpy) ContentAdult(_ context.Context, kind, id string) (bool, error) {
	return spy.adult[kind+":"+id], spy.lookupErr
}

func TestCreateMovieAndSeriesPersistAdultFlagWithoutReplacingAgeRating(t *testing.T) {
	repository := &adultRepositorySpy{}
	service := NewService(repository, metadataStub{})
	actor := Actor{ID: "super-1", Role: domain.RoleSuperAdmin}
	movie, err := service.CreateMovie(context.Background(), actor, CreateMovieCommand{Title: "Movie", PlaybackURL: "https://cdn.test/movie.m3u8", SourceType: "HLS", AgeRating: "+13", RatingReviewReason: "Revisión editorial", Adult: true})
	if err != nil || !movie.Adult || movie.AgeRating != "+13" || len(repository.movies) != 1 || !repository.movies[0].Adult {
		t.Fatalf("movie=%+v err=%v", movie, err)
	}
	series, err := service.CreateSeries(context.Background(), actor, CreateSeriesCommand{Title: "Series", AgeRating: "+13", RatingReviewReason: "Revisión editorial", Adult: true})
	if err != nil || !series.Adult || series.AgeRating != "+13" || len(repository.series) != 1 || !repository.series[0].Adult {
		t.Fatalf("series=%+v err=%v", series, err)
	}
	for _, audit := range repository.audits {
		if audit.Metadata["adult"] != true {
			t.Fatalf("audit=%+v", audit)
		}
		data, _ := json.Marshal(audit.Metadata)
		if strings.Contains(string(data), "https:") || strings.Contains(strings.ToLower(string(data)), "pin") {
			t.Fatalf("unsafe audit: %s", data)
		}
	}
}

func TestOnlySuperAdminCanCreateAdultCatalog(t *testing.T) {
	for _, role := range []domain.Role{domain.RoleSuperAdmin, domain.RoleContentManager, domain.RoleSupport} {
		for _, kind := range []string{"CATEGORY", "CHANNEL", "MOVIE", "SERIES"} {
			t.Run(string(role)+"/"+kind, func(t *testing.T) {
				repository := &adultRepositorySpy{}
				service, actor := NewService(repository, metadataStub{}), Actor{Role: role}
				var err error
				switch kind {
				case "CATEGORY":
					_, err = service.CreateCategory(context.Background(), actor, CreateCategoryCommand{Name: "Restricted", Adult: true})
				case "CHANNEL":
					_, err = service.CreateChannel(context.Background(), actor, CreateChannelCommand{Name: "Restricted", CategoryID: "category-1", PlaybackURL: "https://cdn.test/live.m3u8", Adult: true})
				case "MOVIE":
					_, err = service.CreateMovie(context.Background(), actor, CreateMovieCommand{Title: "Restricted", PlaybackURL: "https://cdn.test/movie.mp4", SourceType: "MP4", Adult: true})
				case "SERIES":
					_, err = service.CreateSeries(context.Background(), actor, CreateSeriesCommand{Title: "Restricted", Adult: true})
				}
				if role == domain.RoleSuperAdmin {
					if err != nil {
						t.Fatal(err)
					}
				} else if !errors.Is(err, ErrForbidden) {
					t.Fatalf("err=%v, want forbidden", err)
				}
				if role != domain.RoleSuperAdmin && len(repository.audits) != 0 {
					t.Fatal("denied creation wrote audit")
				}
			})
		}
	}
}

func TestAdultCatalogUpdateAuthorization(t *testing.T) {
	for _, kind := range []string{"CATEGORY", "CHANNEL", "MOVIE", "SERIES"} {
		for _, currentAdult := range []bool{false, true} {
			for _, submitted := range []*bool{nil, boolValue(false), boolValue(true)} {
				for _, role := range []domain.Role{domain.RoleSuperAdmin, domain.RoleContentManager, domain.RoleSupport} {
					repository := &adultRepositorySpy{adult: map[string]bool{kind + ":item-1": currentAdult}}
					service, actor := NewService(repository, metadataStub{}), Actor{Role: role}
					var err error
					switch kind {
					case "CATEGORY":
						_, err = service.UpdateCategory(context.Background(), actor, "item-1", UpdateCategoryCommand{Adult: submitted})
					case "CHANNEL":
						_, err = service.UpdateChannel(context.Background(), actor, "item-1", UpdateChannelCommand{Adult: submitted})
					case "MOVIE":
						_, err = service.UpdateMovie(context.Background(), actor, "item-1", UpdateMovieCommand{Adult: submitted})
					case "SERIES":
						_, err = service.UpdateSeries(context.Background(), actor, "item-1", UpdateSeriesCommand{Adult: submitted})
					}
					allowed := role == domain.RoleSuperAdmin || role == domain.RoleContentManager && !currentAdult && (submitted == nil || !*submitted)
					if allowed && err != nil || !allowed && !errors.Is(err, ErrForbidden) {
						t.Fatalf("kind=%s role=%s current=%v submitted=%v err=%v allowed=%v", kind, role, currentAdult, submitted, err, allowed)
					}
					if !allowed && (len(repository.audits) != 0 || repository.replacedSource.URL != "") {
						t.Fatal("denied update had side effects")
					}
				}
			}
		}
	}
}

func TestAdultCategoryMakesChannelEffectiveAdultAndPreservesExplicitFlag(t *testing.T) {
	for _, role := range []domain.Role{domain.RoleContentManager, domain.RoleSuperAdmin} {
		repository := &adultRepositorySpy{adult: map[string]bool{"CATEGORY:adult-category": true}}
		service, actor := NewService(repository, metadataStub{}), Actor{Role: role}
		channel, err := service.CreateChannel(context.Background(), actor, CreateChannelCommand{Name: "Inherited", CategoryID: "adult-category", PlaybackURL: "https://cdn.test/live.m3u8"})
		if role == domain.RoleContentManager {
			if !errors.Is(err, ErrForbidden) || len(repository.channels) != 0 {
				t.Fatalf("channel=%+v err=%v", channel, err)
			}
			categoryID := "adult-category"
			_, err = service.UpdateChannel(context.Background(), actor, "channel-1", UpdateChannelCommand{CategoryID: &categoryID})
			if !errors.Is(err, ErrForbidden) {
				t.Fatalf("move into adult category: %v", err)
			}
		} else if err != nil || channel.Adult || len(repository.channels) != 1 || repository.channels[0].Adult || repository.audits[0].Metadata["adult"] != true {
			t.Fatalf("channel=%+v audit=%+v err=%v", channel, repository.audits, err)
		}
	}
}

func TestAdultLookupFailureDeniesMutationBeforeSourceReplacement(t *testing.T) {
	failure := errors.New("lookup unavailable")
	repository := &adultRepositorySpy{lookupErr: failure}
	service := NewService(repository, metadataStub{})
	source := "https://cdn.test/replacement.mp4"
	_, err := service.UpdateMovie(context.Background(), Actor{Role: domain.RoleContentManager}, "movie-1", UpdateMovieCommand{PlaybackURL: &source})
	if !errors.Is(err, failure) || repository.replacedSource.URL != "" || len(repository.audits) != 0 {
		t.Fatalf("err=%v source=%+v", err, repository.replacedSource)
	}
}

func boolValue(value bool) *bool { return &value }

func TestContentManagerCannotMutateAdultCatalogThroughAuxiliaryOperations(t *testing.T) {
	ctx, actor := context.Background(), Actor{Role: domain.RoleContentManager}
	operations := map[string]func(Service) error{
		"archive":             func(s Service) error { return s.ArchiveContent(ctx, actor, "MOVIE", "adult-1") },
		"validate source":     func(s Service) error { _, err := s.ValidateSource(ctx, actor, "MOVIE", "adult-1"); return err },
		"recapture thumbnail": func(s Service) error { _, err := s.RecaptureThumbnail(ctx, actor, "MOVIE", "adult-1"); return err },
		"retry processing":    func(s Service) error { _, err := s.RetryMediaProcessing(ctx, actor, "EPISODE", "adult-1"); return err },
		"review markers": func(s Service) error {
			return s.ReviewMarkerCertification(ctx, actor, "EPISODE", "adult-1", MarkerCertificationReviewCommand{Kind: domain.DetectionCredits, Action: MarkerReviewConfirm})
		},
		"detect intros": func(s Service) error { return s.QueueSeasonIntroDetection(ctx, actor, "adult-1") },
		"create season": func(s Service) error {
			_, err := s.CreateSeason(ctx, actor, "adult-1", CreateSeasonCommand{Number: 1})
			return err
		},
		"update season": func(s Service) error {
			_, err := s.UpdateSeason(ctx, actor, "adult-1", UpdateSeasonCommand{})
			return err
		},
		"create episode": func(s Service) error {
			_, err := s.CreateEpisode(ctx, actor, "adult-1", CreateEpisodeCommand{Title: "Episode", Number: 1})
			return err
		},
		"update episode": func(s Service) error {
			_, err := s.UpdateEpisode(ctx, actor, "adult-1", UpdateEpisodeCommand{})
			return err
		},
	}
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			repository := &adultRepositorySpy{adult: map[string]bool{"MOVIE:adult-1": true, "SERIES:adult-1": true, "SEASON:adult-1": true, "EPISODE:adult-1": true}}
			err := operation(NewService(repository, metadataStub{}))
			if !errors.Is(err, ErrForbidden) || len(repository.audits) != 0 {
				t.Fatalf("err=%v audits=%+v", err, repository.audits)
			}
		})
	}
}

type mixedSeasonRepositorySpy struct {
	adultRepositorySpy
	episodeAdult  map[string]bool
	episodeStatus map[string]string
	introScopeErr error
}

func (spy *mixedSeasonRepositorySpy) IntroDetectionAdult(_ context.Context, entityType, entityID string) (bool, error) {
	if spy.introScopeErr != nil {
		return false, spy.introScopeErr
	}
	if entityType != "SEASON" && entityType != "EPISODE" {
		return false, ErrUnsupportedContentType
	}
	for _, adult := range spy.episodeAdult {
		if adult {
			return true, nil
		}
	}
	return spy.adult["SERIES:series-1"], nil
}

func (spy *mixedSeasonRepositorySpy) QueueIntroDetection(ctx context.Context, seasonID string) error {
	for id := range spy.episodeStatus {
		spy.episodeStatus[id] = "PENDING"
	}
	return spy.repositorySpy.QueueIntroDetection(ctx, seasonID)
}

func (spy *mixedSeasonRepositorySpy) QueueIntroDetectionForEpisode(ctx context.Context, episodeID string) error {
	return spy.QueueIntroDetection(ctx, "season-1")
}

func TestQueueSeasonIntroDetectionAuthorizesEveryAffectedEpisode(t *testing.T) {
	testIntroDetectionAffectedEpisodeAuthorization(t, false)
}

func TestRetryOrdinaryEpisodeAuthorizesEveryAffectedSeasonEpisode(t *testing.T) {
	testIntroDetectionAffectedEpisodeAuthorization(t, true)
}

func testIntroDetectionAffectedEpisodeAuthorization(t *testing.T, retry bool) {
	t.Helper()
	for _, siblingAdult := range []bool{false, true} {
		for _, role := range []domain.Role{domain.RoleSuperAdmin, domain.RoleContentManager, domain.RoleSupport} {
			name := string(role) + "/ordinary-season"
			if siblingAdult {
				name = string(role) + "/mixed-season"
			}
			t.Run(name, func(t *testing.T) {
				repository := &mixedSeasonRepositorySpy{
					adultRepositorySpy: adultRepositorySpy{repositorySpy: repositorySpy{sourceStatus: "VALID"}, adult: map[string]bool{"SERIES:series-1": false, "SEASON:season-1": false, "EPISODE:ordinary-1": false, "EPISODE:sibling-1": siblingAdult}},
					episodeAdult:       map[string]bool{"ordinary-1": false, "sibling-1": siblingAdult},
					episodeStatus:      map[string]string{"ordinary-1": "NOT_ANALYZED", "sibling-1": "NOT_ANALYZED"},
				}
				service, actor := NewService(repository, metadataStub{}), Actor{Role: role}
				var err error
				if retry {
					_, err = service.RetryMediaProcessing(context.Background(), actor, "EPISODE", "ordinary-1")
				} else {
					err = service.QueueSeasonIntroDetection(context.Background(), actor, "season-1")
				}
				allowed := role == domain.RoleSuperAdmin || role == domain.RoleContentManager && !siblingAdult
				if allowed {
					if err != nil || repository.queuedIntroSeason != "season-1" || len(repository.audits) != 1 {
						t.Fatalf("allowed operation: err=%v intro=%s audits=%d", err, repository.queuedIntroSeason, len(repository.audits))
					}
					for id, status := range repository.episodeStatus {
						if status != "PENDING" {
							t.Errorf("episode %s status=%s", id, status)
						}
					}
					if retry && (len(repository.queuedProcessing) != 2 || len(repository.queuedMarkerAnalyses) != 1) {
						t.Fatalf("missing retry work: media=%v markers=%v", repository.queuedProcessing, repository.queuedMarkerAnalyses)
					}
				} else {
					if !errors.Is(err, ErrForbidden) {
						t.Errorf("err=%v, want forbidden", err)
					}
					assertNoIntroDetectionSideEffects(t, repository)
				}
			})
		}
	}
}

func TestIntroDetectionScopeLookupFailureDeniesBothEntrancesBeforeWrites(t *testing.T) {
	for _, retry := range []bool{false, true} {
		repository := &mixedSeasonRepositorySpy{
			adultRepositorySpy: adultRepositorySpy{repositorySpy: repositorySpy{sourceStatus: "VALID"}},
			episodeStatus:      map[string]string{"ordinary-1": "NOT_ANALYZED", "sibling-1": "NOT_ANALYZED"},
			introScopeErr:      errors.New("season classification unavailable"),
		}
		service, actor := NewService(repository, metadataStub{}), Actor{Role: domain.RoleContentManager}
		var err error
		if retry {
			_, err = service.RetryMediaProcessing(context.Background(), actor, "EPISODE", "ordinary-1")
		} else {
			err = service.QueueSeasonIntroDetection(context.Background(), actor, "season-1")
		}
		if !errors.Is(err, repository.introScopeErr) {
			t.Errorf("retry=%v err=%v", retry, err)
		}
		assertNoIntroDetectionSideEffects(t, repository)
	}
}

func assertNoIntroDetectionSideEffects(t *testing.T, repository *mixedSeasonRepositorySpy) {
	t.Helper()
	if repository.queuedIntroSeason != "" || len(repository.queuedProcessing) != 0 || len(repository.queuedMarkerAnalyses) != 0 || len(repository.audits) != 0 {
		t.Errorf("denied operation wrote: intro=%q media=%v markers=%v audits=%v", repository.queuedIntroSeason, repository.queuedProcessing, repository.queuedMarkerAnalyses, repository.audits)
	}
	for id, status := range repository.episodeStatus {
		if status != "NOT_ANALYZED" {
			t.Errorf("denied operation changed episode %s to %s", id, status)
		}
	}
}
