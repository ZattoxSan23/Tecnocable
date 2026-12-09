package application

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	authdomain "tecnocable-go/backend/internal/auth/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

type reauthStub struct {
	customer string
	err      error
}

func (s reauthStub) Authenticate(context.Context, string, string) (authdomain.CustomerSnapshot, error) {
	return authdomain.CustomerSnapshot{CustomerRef: s.customer}, s.err
}

type adultPinsMemory struct {
	mu     sync.Mutex
	hashes map[string]string
}

func (m *adultPinsMemory) WithAdultPINLock(_ context.Context, profileID string, fn func(AdultPINState) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fn(adultPinStateMemory{m, profileID})
}

type adultPinStateMemory struct {
	m         *adultPinsMemory
	profileID string
}

func (s adultPinStateMemory) GetAdultPINHash(context.Context, string) (string, error) {
	return s.m.hashes[s.profileID], nil
}
func (s adultPinStateMemory) UpsertAdultPINHash(_ context.Context, _ string, hash string) error {
	s.m.hashes[s.profileID] = hash
	return nil
}

type adultProfilesMemory struct{ profiles map[string]authdomain.Profile }

func (m adultProfilesMemory) ListOwned(_ context.Context, customer string) ([]authdomain.Profile, error) {
	var out []authdomain.Profile
	for _, p := range m.profiles {
		if p.CustomerRef == customer {
			out = append(out, p)
		}
	}
	return out, nil
}
func (m adultProfilesMemory) GetOwned(_ context.Context, customer, id string) (authdomain.Profile, error) {
	p, ok := m.profiles[id]
	if !ok || p.CustomerRef != customer {
		return authdomain.Profile{}, ErrProfileNotFound
	}
	return p, nil
}

func TestAdultPinsAreIndependentAndGrantsStayOnSelectedProfile(t *testing.T) {
	ctx := context.Background()
	profiles := adultProfilesMemory{map[string]authdomain.Profile{
		"a":   {ID: "a", CustomerRef: "c", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: profiledomain.Maturity18},
		"b":   {ID: "b", CustomerRef: "c", Type: authdomain.ProfileAdult, MaturityLevel: profiledomain.Maturity18},
		"kid": {ID: "kid", CustomerRef: "c", Type: authdomain.ProfileKids},
	}}
	pins := &adultPinsMemory{hashes: map[string]string{}}
	grants := &grantsMemory{}
	service := NewService(profiles, pins, hasherStub{}, grants, &settingsMemory{settings: map[string]profiledomain.ParentalSettings{"c": {CustomerRef: "c", AdultContentEnabled: true}}})
	for id, pin := range map[string]string{"a": "123456", "b": "567890"} {
		if err := service.SetPIN(ctx, "c", id, "", pin); err != nil {
			t.Fatalf("set %s: %v", id, err)
		}
	}
	if pins.hashes["a"] == pins.hashes["b"] {
		t.Fatal("adult profiles share a PIN hash")
	}
	if _, err := service.CreateAdultGrant(ctx, "c", "b", "123456"); !errors.Is(err, ErrInvalidPIN) {
		t.Fatalf("cross-profile PIN: %v", err)
	}
	grant, err := service.CreateAdultGrant(ctx, "c", "a", "123456")
	if err != nil {
		t.Fatal(err)
	}
	if valid, _ := service.ValidAdultGrant(ctx, "c", "b", grant.Token); valid {
		t.Fatal("grant crossed profile")
	}
	if _, err := service.CreateAdultGrant(ctx, "c", "kid", "123456"); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("child grant: %v", err)
	}
	if err := service.SetPIN(ctx, "c", "b", "", "000000"); !errors.Is(err, ErrCurrentPINRequired) {
		t.Fatalf("missing current PIN: %v", err)
	}
	if err := service.SetPIN(ctx, "c", "b", "567890", "000000"); err != nil {
		t.Fatal(err)
	}
	if pins.hashes["a"] != "hash-of-123456" {
		t.Fatal("changing B changed A")
	}
}

func TestPrincipalAdultCanEnableDisabledCatalogAfterVerifyingPIN(t *testing.T) {
	ctx := context.Background()
	profiles := adultProfilesMemory{map[string]authdomain.Profile{
		"adult": {ID: "adult", CustomerRef: "c", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: profiledomain.Maturity18},
	}}
	pins := &adultPinsMemory{hashes: map[string]string{"adult": "hash-of-0042"}}
	settings := &settingsMemory{settings: map[string]profiledomain.ParentalSettings{
		"c": {CustomerRef: "c", PINConfigured: true, AdultContentEnabled: false, LockAdultProfile: true},
	}}
	service := NewService(profiles, pins, hasherStub{}, &grantsMemory{}, settings)

	if _, err := service.CreateAdultGrant(ctx, "c", "adult", "9999"); !errors.Is(err, ErrInvalidPIN) {
		t.Fatalf("wrong PIN granted access: %v", err)
	}
	if settings.GetOrCreate("c").AdultContentEnabled {
		t.Fatal("incorrect PIN enabled adult catalog")
	}
	grant, err := service.CreateAdultGrant(ctx, "c", "adult", "0042")
	if err != nil {
		t.Fatalf("valid PIN could not authorize settings change: %v", err)
	}
	if settings.GetOrCreate("c").AdultContentEnabled {
		t.Fatal("grant alone must not enable adult catalog")
	}
	if err := service.UpdateSettings(ctx, profiledomain.ParentalSettings{
		CustomerRef: "c", AdultContentEnabled: true, LockAdultProfile: true,
	}, grant.Token); err != nil {
		t.Fatalf("verified principal could not enable adult catalog: %v", err)
	}
	if !settings.GetOrCreate("c").AdultContentEnabled {
		t.Fatal("adult catalog remained disabled")
	}
}

func TestLegacyAccountPINCannotUnlockSecondaryAdult(t *testing.T) {
	profiles := adultProfilesMemory{map[string]authdomain.Profile{
		"secondary": {ID: "secondary", CustomerRef: "c", Type: authdomain.ProfileAdult, MaturityLevel: profiledomain.Maturity18},
	}}
	legacy := &pinsMemory{hash: "hash-of-1234"}
	perProfile := &adultPinsMemory{hashes: map[string]string{}}
	service := NewService(profiles, legacy, perProfile, hasherStub{}, &grantsMemory{}, &settingsMemory{settings: map[string]profiledomain.ParentalSettings{"c": {CustomerRef: "c", AdultContentEnabled: true}}})
	if _, err := service.CreateAdultGrant(context.Background(), "c", "secondary", "1234"); !errors.Is(err, ErrParentalSetupRequired) {
		t.Fatalf("legacy account PIN opened secondary: %v", err)
	}
}

func TestExistingAdultPINGenerationRequiresCurrentPINOrPrincipalReauth(t *testing.T) {
	ctx := context.Background()
	profiles := adultProfilesMemory{map[string]authdomain.Profile{
		"a": {ID: "a", CustomerRef: "c", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: profiledomain.Maturity18},
		"b": {ID: "b", CustomerRef: "c", Type: authdomain.ProfileAdult, MaturityLevel: profiledomain.Maturity18},
	}}
	pins := &adultPinsMemory{hashes: map[string]string{"b": "hash-of-1234"}}
	service := NewService(profiles, pins, hasherStub{}, &grantsMemory{}).WithAdultPINNotifier(devOnlyNotifierStub{}, "dev")
	service = service.WithAdultPINReauth(reauthStub{customer: "other"})
	if _, err := service.GenerateAdultPINWithAuthorization(ctx, "c", "b", "", "12345678", "password"); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("cross-account reauth: %v", err)
	}
	if pins.hashes["b"] != "hash-of-1234" {
		t.Fatal("cross-account reauth changed PIN")
	}
	if _, err := service.GenerateAdultPINWithAuthorization(ctx, "c", "b", "0000", "", ""); !errors.Is(err, ErrInvalidPIN) {
		t.Fatalf("wrong current PIN: %v", err)
	}
	service.random = strings.NewReader("\x00\x00\x2a\x00\x00\x2b")
	if _, err := service.GenerateAdultPINWithAuthorization(ctx, "c", "b", "1234", "", ""); err != nil {
		t.Fatalf("current PIN regen: %v", err)
	}
	if pins.hashes["b"] == "hash-of-1234" {
		t.Fatal("valid current PIN did not regenerate")
	}
	previous := pins.hashes["b"]
	service = service.WithAdultPINReauth(reauthStub{customer: "c"})
	if _, err := service.GenerateAdultPINWithAuthorization(ctx, "c", "b", "", "12345678", "password"); err != nil {
		t.Fatalf("principal reauth regeneration: %v", err)
	}
	if pins.hashes["b"] == previous {
		t.Fatal("valid principal reauth did not regenerate")
	}
}
