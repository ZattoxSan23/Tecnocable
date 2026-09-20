package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/playback/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

var (
	ErrUnauthorized                  = errors.New("unauthorized")
	ErrCustomerInactive              = errors.New("customer inactive")
	ErrContentUnavailable            = errors.New("content unavailable")
	ErrParentalSetupRequired         = errors.New("parental PIN setup required")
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
	GetSettings(ctx context.Context, customerRef string) (profiledomain.ParentalSettings, error)
	Valid(ctx context.Context, customerRef, token string) (bool, error)
}

type LeaseManager interface {
	Acquire(ctx context.Context, customerRef, playbackID string, limit int, ttl time.Duration) error
	Heartbeat(ctx context.Context, customerRef, playbackID string, ttl time.Duration) error
	Release(ctx context.Context, customerRef, playbackID string) error
}

type CreateCommand struct {
	CustomerRef   string
	ProfileID     string
	ContentType   domain.ContentType
	ContentID     string
	ParentalGrant string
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
	if content.MaturityLevel > profile.MaturityLevel {
		return domain.Info{}, ErrContentUnavailable
	}
	if content.MaturityLevel == profiledomain.Maturity18 {
		if profile.Type != domain.ProfileAdult || profile.MaturityLevel != profiledomain.Maturity18 {
			return domain.Info{}, ErrContentUnavailable
		}
		settings, setupErr := service.grants.GetSettings(ctx, command.CustomerRef)
		if setupErr != nil {
			return domain.Info{}, setupErr
		}
		if !settings.PINConfigured {
			return domain.Info{}, ErrParentalSetupRequired
		}
		if !settings.AdultContentEnabled {
			return domain.Info{}, ErrContentUnavailable
		}
		if strings.TrimSpace(command.ParentalGrant) == "" {
			return domain.Info{}, ErrParentalAuthorizationRequired
		}
		granted, grantErr := service.grants.Valid(ctx, command.CustomerRef, command.ParentalGrant)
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
