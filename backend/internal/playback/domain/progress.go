package domain

import (
	"context"
	"errors"
)

var ErrProgressNotFound = errors.New("progress not found")
var ErrProfileNotOwned = errors.New("profile not owned")

type ProgressRepository interface {
	Get(ctx context.Context, profileID string, contentType ContentType, contentID string) (Progress, error)
	Upsert(ctx context.Context, progress Progress) error
	ListByProfile(ctx context.Context, profileID string, contentTypes ...ContentType) ([]Progress, error)
}

type ProgressService interface {
	GetProgress(ctx context.Context, customerRef, profileID string, contentType ContentType, contentID string) (Progress, error)
	SaveProgress(ctx context.Context, customerRef, profileID string, contentType ContentType, contentID string, positionSec, durationSec int64, parentalGrant ...string) error
	ListProgress(ctx context.Context, customerRef, profileID string) ([]Progress, error)
}
