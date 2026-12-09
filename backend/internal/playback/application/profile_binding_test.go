package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"tecnocable-go/backend/internal/playback/domain"
)

type profileBindingStub struct {
	profile, playback  string
	err                error
	refreshed, unbound bool
}

func (s *profileBindingStub) BindProfile(_ context.Context, _, playback, profile string, _ time.Duration) error {
	s.profile, s.playback = profile, playback
	return s.err
}
func (s *profileBindingStub) RefreshProfile(context.Context, string, string, time.Duration) error {
	s.refreshed = true
	return s.err
}
func (s *profileBindingStub) UnbindProfile(context.Context, string, string) error {
	s.unbound = true
	return s.err
}

func TestPlaybackBindsProfileAndFailsClosedWhenBindingFails(t *testing.T) {
	service := fixture(false, true, nil, time.Now())
	bindings := &profileBindingStub{}
	service = service.WithProfileBindings(bindings)
	info, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"})
	if err != nil || bindings.profile != "profile-1" || bindings.playback != info.ID {
		t.Fatalf("binding=%+v info=%+v err=%v", bindings, info, err)
	}
	if err := service.Heartbeat(context.Background(), "customer-1", info.ID); err != nil || !bindings.refreshed {
		t.Fatalf("heartbeat binding: %v", err)
	}
	if err := service.Release(context.Background(), "customer-1", info.ID); err != nil || !bindings.unbound {
		t.Fatalf("release binding: %v", err)
	}
	bindings.err = errors.New("redis down")
	if _, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"}); err == nil {
		t.Fatal("playback created without profile binding")
	}
}
