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
	AdultPINConfigured(ctx context.Context, customerRef, profileID string) (bool, error)
	ValidAdultGrant(ctx context.Context, customerRef, profileID, token string) (bool, error)
}

type LeaseManager interface {
	Acquire(ctx context.Context, customerRef, playbackID string, limit int, ttl time.Duration) error
	Heartbeat(ctx context.Context, customerRef, playbackID string, ttl time.Duration) error
	Release(ctx context.Context, customerRef, playbackID string) error
}
type ProfileLeaseBindings interface {
	BindProfile(context.Context, string, string, string, time.Duration) error
	RefreshProfile(context.Context, string, string, time.Duration) error
	UnbindProfile(context.Context, string, string) error
}
type PolicyLeaseBindings interface {
	BindPolicy(context.Context, string, string, string, bool, time.Duration) error
	PolicyFor(context.Context, string, string) (string, bool, error)
	RefreshPolicy(context.Context, string, string, time.Duration) error
	UnbindPolicy(context.Context, string, string) error
}
type AudienceRecorder interface {
	RegisterPlayback(context.Context, string, string, string, string, string) error
	RefreshPlayback(context.Context, string, string) error
	ClosePlayback(context.Context, string, string) error
}

type CreateCommand struct {
	CustomerRef   string
	ProfileID     string
	ContentType   domain.ContentType
	ContentID     string
	ParentalGrant string
}

type MediaURLBuilder interface {
	URL(string, string, string, string) (string, error)
}
type ActiveLeaseChecker interface {
	Active(context.Context, string, string) (bool, error)
}

type MediaAuthorization struct {
	ContentType      domain.ContentType
	ContentID, Grant string
}
type MediaAuthorizationBindings interface {
	BindMediaAuthorization(context.Context, string, string, MediaAuthorization, time.Duration) error
	MediaAuthorization(context.Context, string, string) (MediaAuthorization, error)
}
type Service struct {
	mediaAuthorizations MediaAuthorizationBindings
	mediaURLs           MediaURLBuilder
	customers           CustomerProvider
	profiles            ProfileRepository
	contents            ContentRepository
	resolver            URLResolver
	grants              ParentalGrantChecker
	leases              LeaseManager
	profileBindings     ProfileLeaseBindings
	policyBindings      PolicyLeaseBindings
	audience            AudienceRecorder
	heartbeatInterval   time.Duration
	leaseTTL            time.Duration
	now                 func() time.Time
}

func (service Service) WithAudience(recorder AudienceRecorder) Service {
	service.audience = recorder
	return service
}

func (service Service) WithProfileBindings(bindings ProfileLeaseBindings) Service {
	service.profileBindings = bindings
	return service
}

func (service Service) WithPolicyBindings(bindings PolicyLeaseBindings) Service {
	service.policyBindings = bindings
	return service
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
	if content.Adult {
		if err := service.authorizeAdult(ctx, command.CustomerRef, command.ProfileID, profile, command.ParentalGrant); err != nil {
			return domain.Info{}, err
		}
	}
	resolved, err := service.resolver.Resolve(ctx, content.SourceID)
	if err != nil {
		return domain.Info{}, ErrContentUnavailable
	}
	if resolved.PreparedKey != "" && (service.mediaURLs == nil || service.mediaAuthorizations == nil) {
		return domain.Info{}, ErrContentUnavailable
	}
	playbackID := uuid.NewString()
	if err := service.leases.Acquire(ctx, command.CustomerRef, playbackID, customer.Plan.MaxConcurrentStreams, service.leaseTTL); err != nil {
		return domain.Info{}, err
	}
	if service.profileBindings != nil {
		if err := service.profileBindings.BindProfile(ctx, command.CustomerRef, playbackID, command.ProfileID, service.leaseTTL); err != nil {
			_ = service.leases.Release(ctx, command.CustomerRef, playbackID)
			return domain.Info{}, err
		}
	}
	if service.policyBindings != nil {
		if err := service.policyBindings.BindPolicy(ctx, command.CustomerRef, playbackID, command.ProfileID, content.Adult, service.leaseTTL); err != nil {
			if service.profileBindings != nil {
				_ = service.profileBindings.UnbindProfile(ctx, command.CustomerRef, playbackID)
			}
			_ = service.leases.Release(ctx, command.CustomerRef, playbackID)
			return domain.Info{}, err
		}
	}
	if resolved.PreparedKey != "" {
		if err = service.mediaAuthorizations.BindMediaAuthorization(ctx, command.CustomerRef, playbackID, MediaAuthorization{ContentType: command.ContentType, ContentID: command.ContentID, Grant: command.ParentalGrant}, service.leaseTTL); err != nil {
			_ = service.Release(ctx, command.CustomerRef, playbackID)
			return domain.Info{}, err
		}
		resolved.URL, err = service.mediaURLs.URL(resolved.PreparedKey, command.CustomerRef, command.ProfileID, playbackID)
		if err != nil {
			_ = service.Release(ctx, command.CustomerRef, playbackID)
			return domain.Info{}, ErrContentUnavailable
		}
	}
	if service.audience != nil {
		_ = service.audience.RegisterPlayback(ctx, command.CustomerRef, command.ProfileID, playbackID, string(content.Type), content.ID)
	}
	expiresAt := resolved.ExpiresAt
	leaseExpiry := service.now().Add(service.leaseTTL)
	if expiresAt.IsZero() || expiresAt.After(leaseExpiry) {
		expiresAt = leaseExpiry
	}
	return domain.Info{ID: playbackID, URL: resolved.URL, Protocol: resolved.Protocol, ExpiresAt: expiresAt, HeartbeatInterval: service.heartbeatInterval, Preview: content.Preview, VideoPresentation: content.VideoPresentation, Subtitles: content.Subtitles}, nil
}

func (service Service) Heartbeat(ctx context.Context, customerRef, playbackID string, parentalGrant ...string) error {
	customer, err := service.customers.FindByRef(ctx, customerRef)
	if err != nil {
		return err
	}
	if !customer.IsActive() {
		_ = service.Release(ctx, customerRef, playbackID)
		return ErrUnauthorized
	}
	if service.policyBindings != nil {
		profileID, adult, err := service.policyBindings.PolicyFor(ctx, customerRef, playbackID)
		if err != nil {
			return err
		}
		if adult {
			profile, err := service.profiles.GetOwned(ctx, customerRef, profileID)
			if err != nil {
				return ErrUnauthorized
			}
			grant := ""
			if len(parentalGrant) > 0 {
				grant = parentalGrant[0]
			}
			if err := service.authorizeAdult(ctx, customerRef, profileID, profile, grant); err != nil {
				return err
			}
		}
	}
	if err := service.leases.Heartbeat(ctx, customerRef, playbackID, service.leaseTTL); err != nil {
		return err
	}
	if service.profileBindings != nil {
		if err := service.profileBindings.RefreshProfile(ctx, customerRef, playbackID, service.leaseTTL); err != nil {
			return err
		}
	}
	if service.policyBindings != nil {
		if err := service.policyBindings.RefreshPolicy(ctx, customerRef, playbackID, service.leaseTTL); err != nil {
			return err
		}
	}
	if service.mediaAuthorizations != nil {
		binding, bindingErr := service.mediaAuthorizations.MediaAuthorization(ctx, customerRef, playbackID)
		if bindingErr == nil {
			if len(parentalGrant) > 0 && parentalGrant[0] != "" {
				binding.Grant = parentalGrant[0]
			}
			if err := service.mediaAuthorizations.BindMediaAuthorization(ctx, customerRef, playbackID, binding, service.leaseTTL); err != nil {
				return err
			}
		} else if !errors.Is(bindingErr, ErrPlaybackNotFound) {
			return bindingErr
		}
	}
	if service.audience != nil {
		_ = service.audience.RefreshPlayback(ctx, customerRef, playbackID)
	}
	return nil
}

func (service Service) Release(ctx context.Context, customerRef, playbackID string) error {
	if service.audience != nil {
		_ = service.audience.ClosePlayback(ctx, customerRef, playbackID)
	}
	if err := service.leases.Release(ctx, customerRef, playbackID); err != nil {
		return err
	}
	if service.policyBindings != nil {
		if err := service.policyBindings.UnbindPolicy(ctx, customerRef, playbackID); err != nil {
			return err
		}
	}
	if service.profileBindings != nil {
		return service.profileBindings.UnbindProfile(ctx, customerRef, playbackID)
	}
	return nil
}

func (service Service) authorizeAdult(ctx context.Context, customerRef, profileID string, profile domain.Profile, grant string) error {
	if profile.Type != domain.ProfileAdult || profile.MaturityLevel != profiledomain.Maturity18 {
		return ErrContentUnavailable
	}
	settings, err := service.grants.GetSettings(ctx, customerRef)
	if err != nil {
		return err
	}
	configured, err := service.grants.AdultPINConfigured(ctx, customerRef, profileID)
	if err != nil {
		return err
	}
	if !configured {
		return ErrParentalSetupRequired
	}
	if !settings.AdultContentEnabled {
		return ErrContentUnavailable
	}
	if strings.TrimSpace(grant) == "" {
		return ErrParentalAuthorizationRequired
	}
	valid, err := service.grants.ValidAdultGrant(ctx, customerRef, profileID, grant)
	if err != nil {
		return err
	}
	if !valid {
		return ErrParentalAuthorizationRequired
	}
	return nil
}

func (s Service) WithMediaURLs(builder MediaURLBuilder) Service { s.mediaURLs = builder; return s }
func (s Service) AuthorizeVOD(ctx context.Context, customerRef, profileID, playbackID string) error {
	checker, ok := s.leases.(ActiveLeaseChecker)
	if !ok || s.policyBindings == nil || s.mediaAuthorizations == nil {
		return ErrUnauthorized
	}
	active, err := checker.Active(ctx, customerRef, playbackID)
	if err != nil || !active {
		return ErrPlaybackNotFound
	}
	bound, _, err := s.policyBindings.PolicyFor(ctx, customerRef, playbackID)
	if err != nil || bound != profileID {
		return ErrUnauthorized
	}
	customer, err := s.customers.FindByRef(ctx, customerRef)
	if err != nil || !customer.IsActive() {
		return ErrUnauthorized
	}
	profile, err := s.profiles.GetOwned(ctx, customerRef, profileID)
	if err != nil {
		return ErrUnauthorized
	}
	authorization, err := s.mediaAuthorizations.MediaAuthorization(ctx, customerRef, playbackID)
	if err != nil {
		return ErrUnauthorized
	}
	content, err := s.contents.FindAvailable(ctx, authorization.ContentType, authorization.ContentID)
	if err != nil || content.MaturityLevel > profile.MaturityLevel {
		return ErrContentUnavailable
	}
	if content.Adult {
		return s.authorizeAdult(ctx, customerRef, profileID, profile, authorization.Grant)
	}
	return nil
}
func (s Service) WithMediaAuthorizations(bindings MediaAuthorizationBindings) Service {
	s.mediaAuthorizations = bindings
	return s
}
