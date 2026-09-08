package application

import (
	"context"
	"errors"
	"testing"
	"time"

	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/playback/domain"
)

type customerStub struct{ customer authdomain.CustomerSnapshot }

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

type grantsStub struct{ granted bool }

func (stub grantsStub) HasValidGrant(context.Context, string, string) (bool, error) {
	return stub.granted, nil
}

type leaseStub struct{ err error }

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

func TestCreateRejectsKidsForAdultContentInBackend(t *testing.T) {
	service := fixture(true, true, nil, time.Now())
	service.profiles = profileStub{profile: domain.Profile{ID: "profile-1", CustomerRef: "customer-1", Type: domain.ProfileKids}}

	_, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"})

	if !errors.Is(err, ErrContentUnavailable) {
		t.Fatalf("error = %v", err)
	}
}

func TestCreateRequiresGrantForAdultProfileAndMapsStreamLimit(t *testing.T) {
	service := fixture(true, false, nil, time.Now())
	command := CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"}
	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("error = %v", err)
	}
	service.grants = grantsStub{granted: true}
	service.leases = leaseStub{err: ErrConcurrentStreamLimit}
	if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrConcurrentStreamLimit) {
		t.Fatalf("error = %v", err)
	}
}

func fixture(adult, granted bool, leaseError error, now time.Time) Service {
	return NewService(
		customerStub{customer: authdomain.CustomerSnapshot{CustomerRef: "customer-1", Status: authdomain.CustomerActive, Plan: authdomain.PlanSnapshot{MaxConcurrentStreams: 2}}},
		profileStub{profile: domain.Profile{ID: "profile-1", CustomerRef: "customer-1", Type: domain.ProfileAdult}},
		contentStub{content: domain.Content{ID: "channel-1", Type: domain.ContentChannel, SourceID: "source-1", Adult: adult}},
		resolverStub{resolved: domain.ResolvedURL{URL: "https://video.example/live.m3u8", Protocol: "HLS", ExpiresAt: now.Add(90 * time.Second)}},
		grantsStub{granted: granted}, leaseStub{err: leaseError}, 30*time.Second, 90*time.Second, func() time.Time { return now },
	)
}
