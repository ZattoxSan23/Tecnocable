package postgres

import (
	"tecnocable-go/backend/internal/audience"
	"testing"
	"time"
)

func TestEventValidation(t *testing.T) {
	good := Event{ProfileID: "00112233-4455-6677-8899-aabbccddeeff", SessionID: "00112233-4455-6677-8899-aabbccddeeff", Sequence: 1, ElapsedRealtimeMS: 1, State: audience.Playing, Foreground: true}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := good
	bad.Sequence = 0
	if bad.Validate() == nil {
		t.Fatal("zero sequence accepted")
	}
	bad = good
	bad.State = audience.Browsing
	if bad.Validate() == nil {
		t.Fatal("missing section accepted")
	}
	bad = good
	bad.State = audience.Playing
	bad.Section = "INVALID"
	if bad.Validate() == nil {
		t.Fatal("invalid section accepted")
	}
}

func TestSessionFreshness(t *testing.T) {
	now := time.Date(2026, 9, 26, 20, 0, 0, 0, time.UTC)
	lease := now.Add(time.Minute)
	s := PlaybackSession{State: audience.Playing, Foreground: true, UpdatedAt: now.Add(-89 * time.Second), LeaseExpiresAt: &lease}
	if !s.FreshPlaying(now) {
		t.Fatal("fresh session rejected")
	}
	s.UpdatedAt = now.Add(-91 * time.Second)
	if s.FreshPlaying(now) {
		t.Fatal("expired session accepted")
	}
	s.UpdatedAt = now
	s.State = audience.Buffering
	if s.FreshPlaying(now) {
		t.Fatal("buffering accepted")
	}
	s.State, s.Closed = audience.Playing, true
	if s.FreshPlaying(now) {
		t.Fatal("closed session accepted")
	}
	s.Closed = false
	s.LeaseExpiresAt = nil
	if s.FreshPlaying(now) {
		t.Fatal("missing lease accepted")
	}
	lease = now
	s.LeaseExpiresAt = &lease
	if s.FreshPlaying(now) {
		t.Fatal("lease expiry boundary accepted")
	}
}
