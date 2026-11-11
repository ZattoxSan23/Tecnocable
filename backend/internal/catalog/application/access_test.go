package application

import (
	"context"
	"errors"
	"testing"

	authdomain "tecnocable-go/backend/internal/auth/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

type accessProfiles struct {
	profile authdomain.Profile
	err     error
}

func (p accessProfiles) GetOwned(context.Context, string, string) (authdomain.Profile, error) {
	return p.profile, p.err
}

type accessParental struct {
	settings    profiledomain.ParentalSettings
	settingsErr error
	grantErr    error
	calls       int
}

func (p *accessParental) GetSettings(context.Context, string) (profiledomain.ParentalSettings, error) {
	return p.settings, p.settingsErr
}
func (p *accessParental) AdultPINConfigured(context.Context, string, string) (bool, error) {
	return p.settings.PINConfigured, p.settingsErr
}

func (p *accessParental) ValidAdultGrant(_ context.Context, customer, profileID, token string) (bool, error) {
	p.calls++
	return customer == "customer-1" && profileID == "profile" && token == "valid-grant", p.grantErr
}

func TestAdultAccessRequiresEnabledSettingAndValidGrant(t *testing.T) {
	for _, tc := range []struct {
		name            string
		enabled, pin    bool
		token, customer string
		want            bool
	}{
		{"disabled", false, true, "valid-grant", "customer-1", false},
		{"missing PIN", true, false, "valid-grant", "customer-1", false},
		{"missing grant", true, true, "", "customer-1", false},
		{"invalid or expired grant", true, true, "invalid", "customer-1", false},
		{"other customer grant", true, true, "valid-grant", "customer-2", false},
		{"valid grant", true, true, "valid-grant", "customer-1", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parental := &accessParental{settings: profiledomain.ParentalSettings{AdultContentEnabled: tc.enabled, PINConfigured: tc.pin}}
			profiles := accessProfiles{profile: authdomain.Profile{ID: "profile", CustomerRef: tc.customer, Type: authdomain.ProfileAdult, MaturityLevel: profiledomain.Maturity18}}
			query, err := NewAccessPolicy(profiles, parental).Query(context.Background(), tc.customer, "profile", tc.token)
			if err != nil || query.AdultAccess.Allowed != tc.want {
				t.Fatalf("access=%+v err=%v want=%v", query, err, tc.want)
			}
			if query.ProfileID != "profile" || query.CustomerRef != tc.customer {
				t.Fatalf("scope lost: %+v", query)
			}
			if parental.calls > 1 {
				t.Fatalf("grant checked %d times", parental.calls)
			}
		})
	}
}

func TestKidsProfileNeverGetsAdultAccessEvenWithAccountGrant(t *testing.T) {
	for _, profile := range []authdomain.Profile{
		{Type: authdomain.ProfileKids, MaturityLevel: profiledomain.Maturity18},
		{Type: authdomain.ProfileAdult, MaturityLevel: profiledomain.Maturity16},
		{Type: authdomain.ProfileType("UNKNOWN"), MaturityLevel: profiledomain.Maturity18},
	} {
		parental := &accessParental{settings: profiledomain.ParentalSettings{AdultContentEnabled: true, PINConfigured: true}}
		got, err := NewAccessPolicy(accessProfiles{profile: profile}, parental).Query(context.Background(), "customer-1", "profile", "valid-grant")
		if err != nil || got.AdultAccess.Allowed || parental.calls != 0 {
			t.Fatalf("ineligible profile=%+v access=%+v calls=%d err=%v", profile, got, parental.calls, err)
		}
	}
}

func TestAdultAccessFailsClosedOnDependencyErrors(t *testing.T) {
	failed := errors.New("unavailable")
	for _, tc := range []struct {
		name                              string
		profileErr, settingsErr, grantErr error
	}{
		{"profile", failed, nil, nil}, {"settings", nil, failed, nil}, {"grant", nil, nil, failed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profiles := accessProfiles{profile: authdomain.Profile{Type: authdomain.ProfileAdult, MaturityLevel: profiledomain.Maturity18}, err: tc.profileErr}
			parental := &accessParental{settings: profiledomain.ParentalSettings{AdultContentEnabled: true, PINConfigured: true}, settingsErr: tc.settingsErr, grantErr: tc.grantErr}
			query, err := NewAccessPolicy(profiles, parental).Query(context.Background(), "customer-1", "profile", "valid-grant")
			if !errors.Is(err, failed) || query.AdultAccess.Allowed {
				t.Fatalf("query=%+v err=%v", query, err)
			}
		})
	}
}
