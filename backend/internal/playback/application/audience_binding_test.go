package application

import (
	"context"
	"errors"
	"tecnocable-go/backend/internal/playback/domain"
	"testing"
	"time"
)

type audienceStub struct {
	registered bool
	closed     bool
	refreshed  bool
	err        error
}

func (s *audienceStub) RegisterPlayback(_ context.Context, customer, profile, session, contentType, contentID string) error {
	s.registered = true
	if customer != "customer-1" || profile != "profile-1" || session == "" || contentType != "CHANNEL" || contentID != "channel-1" {
		return errors.New("incorrect binding")
	}
	return s.err
}
func (s *audienceStub) ClosePlayback(context.Context, string, string) error {
	s.closed = true
	return s.err
}
func (s *audienceStub) RefreshPlayback(context.Context, string, string) error {
	s.refreshed = true
	return s.err
}

func TestPlaybackRegistersValidatedAudienceAndDoesNotBlockVideoOnTelemetryFailure(t *testing.T) {
	s := &audienceStub{err: errors.New("telemetry unavailable")}
	service := fixture(false, true, nil, time.Now()).WithAudience(s)
	_, err := service.Create(context.Background(), CreateCommand{CustomerRef: "customer-1", ProfileID: "profile-1", ContentType: domain.ContentChannel, ContentID: "channel-1"})
	if err != nil || !s.registered {
		t.Fatalf("create=%v registered=%v", err, s.registered)
	}
}

func TestPlaybackHeartbeatRefreshesAudienceLease(t *testing.T) {
	s := &audienceStub{err: errors.New("telemetry unavailable")}
	service := fixture(false, true, nil, time.Now()).WithAudience(s)
	if err := service.Heartbeat(context.Background(), "customer-1", "playback-1"); err != nil {
		t.Fatal(err)
	}
	if !s.refreshed {
		t.Fatal("audience lease was not refreshed")
	}
}
