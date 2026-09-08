package application

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/playback/domain"
)

var (
	ErrUnauthorized                  = errors.New("unauthorized")
	ErrCustomerInactive              = errors.New("customer inactive")
	ErrContentUnavailable            = errors.New("content unavailable")
	ErrParentalAuthorizationRequired = errors.New("parental authorization required")
	ErrConcurrentStreamLimit         = errors.New("concurrent stream limit")
	ErrPlaybackNotFound              = errors.New("playback not found")
)

type CustomerProvider interface {
	FindByRef(ctx context.Context, customerRef string) (authdomain.CustomerSnapshot, error)
}

type ProfileRepository interface {
	GetOwned(ctx context.Context, customerRef, profileID string) (domain.Profile, error)
}

type ContentRepository interface {
	FindAvailable(ctx context.Context, contentType domain.ContentType, contentID string) (domain.Content, error)
}

type URLResolver interface {
	Resolve(ctx context.Context, sourceID string) (domain.ResolvedURL, error)
}

type ParentalGrantChecker interface {
	HasValidGrant(ctx context.Context, customerRef, profileID string) (bool, error)
}

type LeaseManager interface {
	Acquire(ctx context.Context, customerRef, playbackID string, limit int, ttl time.Duration) error
	Heartbeat(ctx context.Context, customerRef, playbackID string, ttl time.Duration) error
	Release(ctx context.Context, customerRef, playbackID string) error
}

type CreateCommand struct {
	CustomerRef string
	ProfileID   string
	ContentType domain.ContentType
	ContentID   string
}

type Service struct {
	customers         CustomerProvider
	profiles          ProfileRepository
	contents          ContentRepository
	resolver          URLResolver
	grants            ParentalGrantChecker
	leases            LeaseManager
	heartbeatInterval time.Duration
	leaseTTL          time.Duration
	now               func() time.Time
}

func NewService(customers CustomerProvider, profiles ProfileRepository, contents ContentRepository, resolver URLResolver, grants ParentalGrantChecker, leases LeaseManager, heartbeatInterval, leaseTTL time.Duration, now func() time.Time) Service {
	return Service{customers: customers, profiles: profiles, contents: contents, resolver: resolver, grants: grants, leases: leases, heartbeatInterval: heartbeatInterval, leaseTTL: leaseTTL, now: now}
}

func (service Service) Create(ctx context.Context, command CreateCommand) (domain.Info, error) {
	customer, err := service.customers.FindByRef(ctx, command.CustomerRef)
	if err != nil {
		return domain.Info{}, ErrUnauthorized
	}
	if !customer.IsActive() {
		return domain.Info{}, ErrCustomerInactive
	}
	profile, err := service.profiles.GetOwned(ctx, command.CustomerRef, command.ProfileID)
	if err != nil {
		return domain.Info{}, ErrUnauthorized
	}
	content, err := service.contents.FindAvailable(ctx, command.ContentType, command.ContentID)
	if err != nil {
		return domain.Info{}, ErrContentUnavailable
	}
	if content.Adult {
		if profile.Type == domain.ProfileKids {
			return domain.Info{}, ErrContentUnavailable
		}
		granted, grantErr := service.grants.HasValidGrant(ctx, command.CustomerRef, command.ProfileID)
		if grantErr != nil {
			return domain.Info{}, grantErr
		}
		if !granted {
			return domain.Info{}, ErrParentalAuthorizationRequired
		}
	}
	resolved, err := service.resolver.Resolve(ctx, content.SourceID)
	if err != nil {
		return domain.Info{}, ErrContentUnavailable
	}
	playbackID := uuid.NewString()
	if err := service.leases.Acquire(ctx, command.CustomerRef, playbackID, customer.Plan.MaxConcurrentStreams, service.leaseTTL); err != nil {
		return domain.Info{}, err
	}
	expiresAt := resolved.ExpiresAt
	leaseExpiry := service.now().Add(service.leaseTTL)
	if expiresAt.IsZero() || expiresAt.After(leaseExpiry) {
		expiresAt = leaseExpiry
	}
	return domain.Info{ID: playbackID, URL: resolved.URL, Protocol: resolved.Protocol, ExpiresAt: expiresAt, HeartbeatInterval: service.heartbeatInterval, Preview: content.Preview, VideoPresentation: content.VideoPresentation, Subtitles: content.Subtitles}, nil
}

func (service Service) Heartbeat(ctx context.Context, customerRef, playbackID string) error {
	return service.leases.Heartbeat(ctx, customerRef, playbackID, service.leaseTTL)
}

func (service Service) Release(ctx context.Context, customerRef, playbackID string) error {
	return service.leases.Release(ctx, customerRef, playbackID)
}
