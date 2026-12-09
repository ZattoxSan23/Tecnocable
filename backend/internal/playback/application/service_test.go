package application

import (
	"context"
	"errors"
	"testing"
	"time"

	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/playback/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

type customerStub struct{ customer authdomain.CustomerSnapshot }

type trackingLease struct {
	leaseStub
	renewed, released bool
}

func (l *trackingLease) Heartbeat(context.Context, string, string, time.Duration) error {
	l.renewed = true
	return nil
}
func (l *trackingLease) Release(context.Context, string, string) error { l.released = true; return nil }

func TestHeartbeatStopsInactiveCustomer(t *testing.T) {
	for _, status := range []authdomain.CustomerStatus{authdomain.CustomerSuspended, authdomain.CustomerExpired, authdomain.CustomerStatus("CANCELLED")} {
		service := fixture(false, false, nil, time.Now())
		service.customers = customerStub{customer: authdomain.CustomerSnapshot{Status: status}}
		leases := &trackingLease{}
		service.leases = leases
		if err := service.Heartbeat(context.Background(), "customer-1", "playback-1"); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("status %s: %v", status, err)
		}
		if leases.renewed || !leases.released {
			t.Fatal("inactive lease renewed or not released")
		}
	}
}

func (stub customerStub) FindByRef(context.Context, string) (authdomain.CustomerSnapshot, error) {
	return stub.customer, nil
}

type profileStub struct{ profile domain.Profile }

func (stub profileStub) GetOwned(context.Context, string, string) (domain.Profile, error) {
	return stub.profile, nil
}

type contentStub struct{ content domain.Content }

func (stub contentStub) FindAvailable(context.Context, domain.ContentType, string) (domain.Content, error) {
	return stub.content, nil
}

type resolverStub struct{ resolved domain.ResolvedURL }

func (stub resolverStub) Resolve(context.Context, string) (domain.ResolvedURL, error) {
	return stub.resolved, nil
}

type grantsStub struct {
	adultEnabled  bool
	pinConfigured bool
	granted       bool
	validCustomer string
	validToken    string
	err           error
	validCalls    *int
}

func (stub grantsStub) GetSettings(context.Context, string) (profiledomain.ParentalSettings, error) {
	return profiledomain.ParentalSettings{PINConfigured: stub.pinConfigured, AdultContentEnabled: stub.adultEnabled}, stub.err
}
func (stub grantsStub) AdultPINConfigured(context.Context, string, string) (bool, error) {
	return stub.pinConfigured, stub.err
}

func TestCreateRejectsDisabledAdultContentDespiteValidGrant(t *testing.T) {
	service := fixture(false, true, nil, time.Now())
	service.contents = contentStub{content: domain.Content{Adult: true, MaturityLevel: profiledomain.Maturity18}}
	service.grants = grantsStub{pinConfigured: true, granted: true, adultEnabled: false}
	_, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ParentalGrant: "valid"})
	if !errors.Is(err, ErrContentUnavailable) {
		t.Fatalf("error=%v", err)
	}
}

func TestCreateRejectsKidsWithMaturity18DespiteValidGrant(t *testing.T) {
	service := fixture(false, true, nil, time.Now())
	service.profiles = profileStub{profile: domain.Profile{Type: domain.ProfileKids, MaturityLevel: profiledomain.Maturity18}}
	service.contents = contentStub{content: domain.Content{Adult: true, MaturityLevel: profiledomain.Maturity18}}
	service.grants = grantsStub{pinConfigured: true, granted: true, adultEnabled: true}
	_, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ParentalGrant: "valid"})
	if !errors.Is(err, ErrContentUnavailable) {
		t.Fatalf("error=%v", err)
	}
}

func TestCreateAllowsOrdinaryRated18WithoutExplicitCatalogGrant(t *testing.T) {
	service := fixture(false, false, nil, time.Now())
	service.contents = contentStub{content: domain.Content{ID: "movie-18", Type: domain.ContentMovie, SourceID: "source-1", MaturityLevel: profiledomain.Maturity18}}
	service.grants = grantsStub{adultEnabled: false, pinConfigured: false}
	if _, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentMovie, ContentID: "movie-18"}); err != nil {
		t.Fatalf("ordinary 18-rated movie must be playable by adult/18 profile: %v", err)
	}
}

func TestCreateProtectsExplicitAdultEvenWithLowMaturityValue(t *testing.T) {
	service := fixture(false, false, nil, time.Now())
	service.contents = contentStub{content: domain.Content{ID: "adult-movie", Type: domain.ContentMovie, SourceID: "source-1", Adult: true, MaturityLevel: profiledomain.MaturityAll}}
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true}
	_, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentMovie, ContentID: "adult-movie"})
	if !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("error=%v", err)
	}
}

func (stub grantsStub) HasPIN(context.Context, string) (bool, error) {
	return stub.pinConfigured, stub.err
}

func (stub grantsStub) ValidAdultGrant(_ context.Context, customerRef, profileID, token string) (bool, error) {
	if stub.validCalls != nil {
		(*stub.validCalls)++
	}
	if stub.err != nil {
		return false, stub.err
	}
	if profileID != "profile-1" || stub.validCustomer != "" && customerRef != stub.validCustomer {
		return false, nil
	}
	if stub.validToken != "" && token != stub.validToken {
		return false, nil
	}
	return stub.granted, nil
}

type leaseStub struct{ err error }

type policyBindingStub struct {
	profileID string
	adult     bool
	bound     bool
}

func (s *policyBindingStub) BindPolicy(_ context.Context, _, _, profileID string, adult bool, _ time.Duration) error {
	s.profileID, s.adult, s.bound = profileID, adult, true
	return nil
}
func (s *policyBindingStub) PolicyFor(context.Context, string, string) (string, bool, error) {
	if !s.bound {
		return "", false, ErrPlaybackNotFound
	}
	return s.profileID, s.adult, nil
}
func (s *policyBindingStub) RefreshPolicy(context.Context, string, string, time.Duration) error {
	return nil
}
func (s *policyBindingStub) UnbindPolicy(context.Context, string, string) error { return nil }

func TestExplicitAdultLeaseCannotRenewAfterGrantExpires(t *testing.T) {
	service := fixture(true, true, nil, time.Now())
	bindings := &policyBindingStub{}
	service = service.WithPolicyBindings(bindings)
	info, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1", ParentalGrant: "grant"})
	if err != nil {
		t.Fatal(err)
	}
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true, granted: false}
	if err := service.Heartbeat(context.Background(), "customer-1", info.ID, "grant"); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("renewal=%v", err)
	}
}

func (stub leaseStub) Acquire(context.Context, string, string, int, time.Duration) error {
	return stub.err
}
func (stub leaseStub) Heartbeat(context.Context, string, string, time.Duration) error {
	return stub.err
}
func (stub leaseStub) Release(context.Context, string, string) error { return stub.err }

func TestCreateAuthorizesThenResolvesAndAcquiresLease(t *testing.T) {
	now := time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC)
	service := fixture(false, true, nil, now)

	info, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"})

	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if info.URL != "https://video.example/live.m3u8" || info.Protocol != "HLS" || info.ID == "" {
		t.Fatalf("Info = %#v", info)
	}
	if info.HeartbeatInterval != 30*time.Second {
		t.Fatalf("heartbeat = %v", info.HeartbeatInterval)
	}
}

func TestCreateIncludesAuthorizedPreviewManifestForVOD(t *testing.T) {
	now := time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC)
	service := fixture(false, true, nil, now)
	service.contents = contentStub{content: domain.Content{
		ID: "movie-1", Type: domain.ContentMovie, SourceID: "source-1",
		Preview: &domain.PreviewThumbnails{VTTURL: "/assets/previews/movie/index.vtt", IntervalSeconds: 10, TileWidth: 320, TileHeight: 180},
	}}

	info, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentMovie, ContentID: "movie-1"})
	if err != nil {
		t.Fatal(err)
	}
	if info.Preview == nil || info.Preview.VTTURL == "" {
		t.Fatalf("preview=%+v", info.Preview)
	}
}

func TestCreateIncludesSubtitleTracksFromContent(t *testing.T) {
	service := fixture(false, true, nil, time.Now())
	service.contents = contentStub{content: domain.Content{
		ID: "movie-1", Type: domain.ContentMovie, SourceID: "source-1",
		Subtitles: []domain.SubtitleTrack{{ID: "es-419", Label: "Español (Latinoamérica)", Language: "es-419", URL: "https://video.example/subtitles/es-419.vtt", MIMEType: "text/vtt", Default: true}},
	}}

	info, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentMovie, ContentID: "movie-1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Subtitles) != 1 || info.Subtitles[0].ID != "es-419" || !info.Subtitles[0].Default {
		t.Fatalf("subtitles=%+v", info.Subtitles)
	}
}

func TestCreateRejectsKidsForContentAboveMaturityInBackend(t *testing.T) {
	service := fixture(false, true, nil, time.Now())
	service.profiles = profileStub{profile: domain.Profile{ID: "profile-1", CustomerRef: "customer-1", Type: domain.ProfileKids, MaturityLevel: profiledomain.Maturity7}}
	service.contents = contentStub{content: domain.Content{ID: "channel-1", Type: domain.ContentChannel, SourceID: "source-1", MaturityLevel: profiledomain.Maturity13}}

	_, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"})

	if !errors.Is(err, ErrContentUnavailable) {
		t.Fatalf("error = %v", err)
	}
}

func TestCreateRequiresPINSetupForMaturity18Content(t *testing.T) {
	service := fixture(false, false, nil, time.Now())
	service.contents = contentStub{content: domain.Content{ID: "channel-1", Type: domain.ContentChannel, SourceID: "source-1", Adult: true, MaturityLevel: profiledomain.Maturity18}}
	service.grants = grantsStub{pinConfigured: false}

	_, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"})
	if !errors.Is(err, ErrParentalSetupRequired) {
		t.Fatalf("error = %v", err)
	}
}

func TestCreateRequiresValidAccountBoundGrantForMaturity18Content(t *testing.T) {
	service := fixture(false, false, nil, time.Now())
	service.contents = contentStub{content: domain.Content{ID: "channel-1", Type: domain.ContentChannel, SourceID: "source-1", Adult: true, MaturityLevel: profiledomain.Maturity18}}
	validCalls := 0
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true, validCalls: &validCalls}
	command := CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"}
	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("error = %v", err)
	}
	if validCalls != 0 {
		t.Fatalf("Valid() calls for empty grant = %d", validCalls)
	}
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true, granted: true, validCustomer: "customer-1", validToken: "customer-1-grant"}
	command.ParentalGrant = "wrong-grant"
	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("wrong grant error = %v", err)
	}
	command.ParentalGrant = "customer-2-grant"
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true, granted: true, validCustomer: "customer-2", validToken: "customer-2-grant"}
	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("different-account grant error = %v", err)
	}
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true, granted: true, validCustomer: "customer-1", validToken: "customer-1-grant"}
	command.ParentalGrant = "customer-1-grant"
	if _, err := service.Create(context.Background(), command); err != nil {
		t.Fatalf("own account grant error = %v", err)
	}
	service.leases = leaseStub{err: ErrConcurrentStreamLimit}
	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrConcurrentStreamLimit) {
		t.Fatalf("error = %v", err)
	}
}

func fixture(adult, granted bool, leaseError error, now time.Time) Service {
	return NewService(
		customerStub{customer: authdomain.CustomerSnapshot{CustomerRef: "customer-1", Status: authdomain.CustomerActive, Plan: authdomain.PlanSnapshot{MaxConcurrentStreams: 2}}},
		profileStub{profile: domain.Profile{ID: "profile-1", CustomerRef: "customer-1", Type: domain.ProfileAdult, MaturityLevel: profiledomain.Maturity18}},
		contentStub{content: domain.Content{ID: "channel-1", Type: domain.ContentChannel, SourceID: "source-1", Adult: adult, MaturityLevel: profiledomain.MaturityAll}},
		resolverStub{resolved: domain.ResolvedURL{URL: "https://video.example/live.m3u8", Protocol: "HLS", ExpiresAt: now.Add(90 * time.Second)}},
		grantsStub{adultEnabled: true, pinConfigured: true, granted: granted}, leaseStub{err: leaseError}, 30*time.Second, 90*time.Second, func() time.Time { return now },
	)
}

func TestPreparedVODRequiresDeliverySigner(t *testing.T) {
	service := fixture(false, false, nil, time.Now())
	service.resolver = resolverStub{resolved: domain.ResolvedURL{PreparedKey: "vod/movie/revision.mp4", Protocol: "MP4"}}
	if _, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1"}); err == nil {
		t.Fatal("prepared source exposed without signer")
	}
}

type activeVODLease struct{ leaseStub }

func (activeVODLease) Active(context.Context, string, string) (bool, error) { return true, nil }

type mediaAuthStub struct{ authorization MediaAuthorization }

func (s mediaAuthStub) BindMediaAuthorization(context.Context, string, string, MediaAuthorization, time.Duration) error {
	return nil
}
func (s mediaAuthStub) MediaAuthorization(context.Context, string, string) (MediaAuthorization, error) {
	return s.authorization, nil
}
func TestVODRangeRechecksAdultGrantAndProfile(t *testing.T) {
	service := fixture(false, false, nil, time.Now())
	service.leases = activeVODLease{}
	service.policyBindings = &policyBindingStub{profileID: "profile-1", adult: true, bound: true}
	service.mediaAuthorizations = mediaAuthStub{authorization: MediaAuthorization{ContentType: domain.ContentMovie, ContentID: "movie-1", Grant: "revoked"}}
	service.contents = contentStub{content: domain.Content{Adult: true, MaturityLevel: profiledomain.Maturity18}}
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true, granted: true}
	if err := service.AuthorizeVOD(context.Background(), "customer-1", "profile-1", "playback-1"); err != nil {
		t.Fatal(err)
	}
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true, granted: false}
	if err := service.AuthorizeVOD(context.Background(), "customer-1", "profile-1", "playback-1"); err == nil {
		t.Fatal("revoked grant can request Range")
	}
	service.grants = grantsStub{adultEnabled: true, pinConfigured: true, granted: true}
	service.profiles = profileStub{profile: domain.Profile{Type: domain.ProfileKids, MaturityLevel: profiledomain.MaturityAll}}
	if err := service.AuthorizeVOD(context.Background(), "customer-1", "profile-1", "playback-1"); err == nil {
		t.Fatal("changed profile can request Range")
	}
}
