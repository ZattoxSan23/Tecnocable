package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"tecnocable-go/backend/internal/playback/domain"
)

type progressRepositoryStub struct {
	profile  domain.Profile
	progress domain.Progress
	saved    domain.Progress
	err      error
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
