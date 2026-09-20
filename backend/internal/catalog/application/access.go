package application

import (
	"context"

	authdomain "tecnocable-go/backend/internal/auth/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

// AdultAccess is resolved for the authenticated account and its owned profile.
// Its zero value excludes adult metadata from every catalog query.
type AdultAccess struct{ Allowed bool }

type Query struct {
	CustomerRef string
	ProfileID   string
	AdultAccess AdultAccess
}

type ProfileRepository interface {
	GetOwned(context.Context, string, string) (authdomain.Profile, error)
}

type ParentalAccess interface {
	GetSettings(context.Context, string) (profiledomain.ParentalSettings, error)
	Valid(context.Context, string, string) (bool, error)
}

type AccessPolicy struct {
	profiles ProfileRepository
	parental ParentalAccess
}

func NewAccessPolicy(profiles ProfileRepository, parental ParentalAccess) AccessPolicy {
	return AccessPolicy{profiles: profiles, parental: parental}
}

func (policy AccessPolicy) Query(ctx context.Context, customerRef, profileID, grant string) (Query, error) {
	query := Query{CustomerRef: customerRef, ProfileID: profileID}
	profile, err := policy.profiles.GetOwned(ctx, customerRef, profileID)
	if err != nil {
		return query, err
	}
	if profile.Type != authdomain.ProfileAdult || profile.MaturityLevel != profiledomain.Maturity18 {
		return query, nil
	}
	settings, err := policy.parental.GetSettings(ctx, customerRef)
	if err != nil || !settings.AdultContentEnabled || !settings.PINConfigured || grant == "" {
		return query, err
	}
	valid, err := policy.parental.Valid(ctx, customerRef, grant)
	query.AdultAccess.Allowed = err == nil && valid
	return query, err
}
