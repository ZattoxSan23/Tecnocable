package application

import (
	"context"
	"time"

	"tecnocable-go/backend/internal/playback/domain"
)

var ErrProgressNotFound = domain.ErrProgressNotFound
var ErrProfileNotOwned = domain.ErrProfileNotOwned

type ProgressRepository interface {
	GetOwned(ctx context.Context, customerRef, profileID string) (domain.Profile, error)
	GetProgress(ctx context.Context, profileID string, contentType domain.ContentType, contentID string) (domain.Progress, error)
	GetAuthorizedMovieDuration(ctx context.Context, customerRef, profileID, movieID string) (int64, error)
	UpsertProgress(ctx context.Context, progress domain.Progress) error
	UpsertProgressAndQualifyMovieView(ctx context.Context, progress domain.Progress) error
	ListProgressByProfile(ctx context.Context, profileID string, contentTypes ...domain.ContentType) ([]domain.Progress, error)
}

type ProgressService struct {
	repo ProgressRepository
	now  func() time.Time
}

func NewProgressService(repo ProgressRepository, now func() time.Time) ProgressService {
	if now == nil {
		now = time.Now
	}
	return ProgressService{repo: repo, now: now}
}

func (s ProgressService) ensureOwned(ctx context.Context, customerRef, profileID string) error {
	profile, err := s.repo.GetOwned(ctx, customerRef, profileID)
	if err != nil {
		return err
	}
	if profile.ID != profileID || profile.CustomerRef != customerRef {
		return ErrProfileNotOwned
	}
	return nil
}

func (s ProgressService) GetProgress(ctx context.Context, customerRef, profileID string, contentType domain.ContentType, contentID string) (domain.Progress, error) {
	if err := s.ensureOwned(ctx, customerRef, profileID); err != nil {
		return domain.Progress{}, err
	}
	return s.repo.GetProgress(ctx, profileID, contentType, contentID)
}

func (s ProgressService) SaveProgress(ctx context.Context, customerRef, profileID string, contentType domain.ContentType, contentID string, positionSec, durationSec int64) error {
	if err := s.ensureOwned(ctx, customerRef, profileID); err != nil {
		return err
	}
	canonicalMovieDuration := int64(0)
	if contentType == domain.ContentMovie {
		var err error
		canonicalMovieDuration, err = s.repo.GetAuthorizedMovieDuration(ctx, customerRef, profileID, contentID)
		if err != nil {
			return err
		}
		if canonicalMovieDuration > 0 {
			durationSec = canonicalMovieDuration
		}
	}
	if positionSec < 0 {
		positionSec = 0
	}
	if durationSec <= 0 {
		durationSec = 1
	}
	if positionSec > durationSec {
		positionSec = durationSec
	}
	completed := false
	if durationSec > 0 && float64(positionSec)/float64(durationSec) >= 0.9 {
		completed = true
	}
	progress := domain.Progress{
		ProfileID:   profileID,
		ContentType: contentType,
		ContentID:   contentID,
		PositionSec: positionSec,
		DurationSec: durationSec,
		UpdatedAt:   s.now(),
		Completed:   completed,
	}
	if contentType == domain.ContentMovie && canonicalMovieDuration > 0 && positionSec >= movieViewQualificationThreshold(durationSec) {
		return s.repo.UpsertProgressAndQualifyMovieView(ctx, progress)
	}
	return s.repo.UpsertProgress(ctx, progress)
}

func movieViewQualificationThreshold(durationSec int64) int64 {
	tenthCeiling := durationSec / 10
	if durationSec%10 != 0 {
		tenthCeiling++
	}
	if tenthCeiling < 120 {
		return tenthCeiling
	}
	return 120
}

func (s ProgressService) ListProgress(ctx context.Context, customerRef, profileID string) ([]domain.Progress, error) {
	if err := s.ensureOwned(ctx, customerRef, profileID); err != nil {
		return nil, err
	}
	return s.repo.ListProgressByProfile(ctx, profileID, domain.ContentMovie, domain.ContentEpisode)
}
