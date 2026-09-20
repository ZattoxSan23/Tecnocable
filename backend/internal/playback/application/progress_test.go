package application

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"tecnocable-go/backend/internal/playback/domain"
)

type progressRepositoryStub struct {
	profile            domain.Profile
	progress           domain.Progress
	saved              domain.Progress
	qualified          domain.Progress
	qualifiedSaves     int
	movieDuration      int64
	movieDurationErr   error
	movieDurationCalls int
	err                error
}

func (stub *progressRepositoryStub) GetOwned(context.Context, string, string) (domain.Profile, error) {
	if stub.err != nil {
		return domain.Profile{}, stub.err
	}
	return stub.profile, nil
}
func (stub *progressRepositoryStub) GetProgress(context.Context, string, domain.ContentType, string) (domain.Progress, error) {
	if stub.err != nil {
		return domain.Progress{}, stub.err
	}
	return stub.progress, nil
}
func (stub *progressRepositoryStub) UpsertProgress(_ context.Context, progress domain.Progress) error {
	stub.saved = progress
	return stub.err
}
func (stub *progressRepositoryStub) UpsertProgressAndQualifyMovieView(_ context.Context, progress domain.Progress) error {
	stub.saved = progress
	stub.qualified = progress
	stub.qualifiedSaves++
	return stub.err
}
func (stub *progressRepositoryStub) GetAuthorizedMovieDuration(context.Context, string, string, string) (int64, error) {
	stub.movieDurationCalls++
	if stub.movieDurationErr != nil {
		return 0, stub.movieDurationErr
	}
	return stub.movieDuration, nil
}
func (stub *progressRepositoryStub) ListProgressByProfile(context.Context, string, ...domain.ContentType) ([]domain.Progress, error) {
	if stub.err != nil {
		return nil, stub.err
	}
	return []domain.Progress{stub.progress}, nil
}

func TestProgressRejectsProfileOwnedByAnotherCustomer(t *testing.T) {
	repo := &progressRepositoryStub{profile: domain.Profile{ID: "profile-1", CustomerRef: "customer-2"}}
	service := NewProgressService(repo, time.Now)

	err := service.SaveProgress(context.Background(), "customer-1", "profile-1", domain.ContentMovie, "movie-1", 10, 100)

	if !errors.Is(err, ErrProfileNotOwned) {
		t.Fatalf("expected ErrProfileNotOwned, got %v", err)
	}
}

func TestProgressMarksNinetyPercentCompletedAndClampsPosition(t *testing.T) {
	now := time.Date(2026, 8, 30, 12, 0, 0, 0, time.UTC)
	repo := &progressRepositoryStub{profile: domain.Profile{ID: "profile-1", CustomerRef: "customer-1"}}
	service := NewProgressService(repo, func() time.Time { return now })

	err := service.SaveProgress(context.Background(), "customer-1", "profile-1", domain.ContentMovie, "movie-1", 120, 100)

	if err != nil {
		t.Fatal(err)
	}
	if repo.saved.PositionSec != 100 || !repo.saved.Completed {
		t.Fatalf("saved=%+v", repo.saved)
	}
}

func TestProgressQualifiesMovieViewAtTheMinimumThreshold(t *testing.T) {
	profile := domain.Profile{ID: "profile-1", CustomerRef: "customer-1"}
	cases := []struct {
		name     string
		position int64
		duration int64
		wantView bool
	}{
		{name: "120 of 7200 qualifies", position: 120, duration: 7200, wantView: true},
		{name: "119 of 7200 does not qualify", position: 119, duration: 7200},
		{name: "exact ceiling tenth qualifies", position: 12, duration: 120, wantView: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			repo := &progressRepositoryStub{profile: profile, movieDuration: test.duration}
			service := NewProgressService(repo, time.Now)

			if err := service.SaveProgress(context.Background(), "customer-1", "profile-1", domain.ContentMovie, "movie-1", test.position, test.duration); err != nil {
				t.Fatal(err)
			}
			if got := repo.qualifiedSaves; (got == 1) != test.wantView {
				t.Fatalf("qualified saves = %d, want view=%t", got, test.wantView)
			}
		})
	}
}

func TestProgressUsesServerMovieDurationInsteadOfClientDuration(t *testing.T) {
	repo := &progressRepositoryStub{
		profile:       domain.Profile{ID: "profile-1", CustomerRef: "customer-1"},
		movieDuration: 7200,
	}
	service := NewProgressService(repo, time.Now)

	if err := service.SaveProgress(context.Background(), "customer-1", "profile-1", domain.ContentMovie, "movie-1", 1, 1); err != nil {
		t.Fatal(err)
	}
	if repo.qualifiedSaves != 0 {
		t.Fatal("client-supplied one-second duration qualified a canonical 7200-second movie")
	}
	if repo.saved.DurationSec != 7200 || repo.saved.PositionSec != 1 {
		t.Fatalf("saved progress = %+v", repo.saved)
	}
}

func TestProgressDoesNotSaveOrQualifyUnavailableMovie(t *testing.T) {
	lookupErr := errors.New("movie unavailable")
	repo := &progressRepositoryStub{
		profile:          domain.Profile{ID: "profile-1", CustomerRef: "customer-1"},
		movieDurationErr: lookupErr,
	}
	service := NewProgressService(repo, time.Now)

	err := service.SaveProgress(context.Background(), "customer-1", "profile-1", domain.ContentMovie, "movie-1", 120, 120)
	if !errors.Is(err, lookupErr) {
		t.Fatalf("error = %v, want unavailable error", err)
	}
	if repo.saved.ContentID != "" || repo.qualifiedSaves != 0 {
		t.Fatalf("unavailable movie changed progress=%+v qualified=%d", repo.saved, repo.qualifiedSaves)
	}
}

func TestProgressQualificationThresholdDoesNotOverflow(t *testing.T) {
	repo := &progressRepositoryStub{
		profile:       domain.Profile{ID: "profile-1", CustomerRef: "customer-1"},
		movieDuration: math.MaxInt64,
	}
	service := NewProgressService(repo, time.Now)

	if err := service.SaveProgress(context.Background(), "customer-1", "profile-1", domain.ContentMovie, "movie-1", 0, math.MaxInt64); err != nil {
		t.Fatal(err)
	}
	if repo.qualifiedSaves != 0 {
		t.Fatal("zero position qualified with maximum duration")
	}
}

func TestProgressDoesNotQualifyEpisodes(t *testing.T) {
	repo := &progressRepositoryStub{profile: domain.Profile{ID: "profile-1", CustomerRef: "customer-1"}}
	service := NewProgressService(repo, time.Now)

	if err := service.SaveProgress(context.Background(), "customer-1", "profile-1", domain.ContentEpisode, "episode-1", 120, 120); err != nil {
		t.Fatal(err)
	}
	if repo.qualifiedSaves != 0 {
		t.Fatalf("episode produced %d qualified saves", repo.qualifiedSaves)
	}
}
