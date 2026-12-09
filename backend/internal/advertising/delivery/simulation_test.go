package delivery

import (
	"testing"
	"time"

	"tecnocable-go/backend/internal/advertising/domain"
)

func TestSimulationLateReturnDoesNotDeliverExpiredSale(t *testing.T) {
	hour := time.Date(2026, 10, 15, 19, 0, 0, 0, time.FixedZone("Lima", -5*3600))
	order := Order{StartsAt: hour, EndsAt: hour.Add(time.Hour)}
	campaign := domain.Campaign{Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, DisplaySeconds: 10}
	policy := Policy{Version: 3, IntervalSeconds: 3600, EntryGraceSeconds: 120}
	for _, tc := range []struct {
		prior    int
		due      time.Time
		possible bool
	}{
		{20 * 60, hour.Add(time.Hour + 20*time.Minute), false},
		{40 * 60, hour.Add(time.Hour), false},
		{50 * 60, hour.Add(50 * time.Minute), true},
		{60 * 60, hour.Add(40 * time.Minute), true},
	} {
		req := SimulationRequest{Order: order, PriorCycleSeconds: tc.prior, Segments: []SimulationSegment{{PlaybackKey: "tv", StartsAt: hour.Add(40 * time.Minute), EndsAt: hour.Add(2 * time.Hour), State: "PLAYING", Foreground: true}}}
		got, err := SimulatePlayback(req, policy, campaign)
		if err != nil || got.WithinSoldWindow != tc.possible || got.FrequencyDueAt == nil || !got.FrequencyDueAt.Equal(tc.due) {
			t.Fatalf("prior %d: result=%+v err=%v", tc.prior, got, err)
		}
		if tc.prior == 20*60 && got.Reason != "FREQUENCY_AFTER_SOLD_WINDOW" {
			t.Fatalf("wrong reason: %+v", got)
		}
		if tc.prior == 60*60 && (got.EarliestPresentationAt == nil || !got.EarliestPresentationAt.Equal(hour.Add(42*time.Minute))) {
			t.Fatalf("entry grace ignored: %+v", got)
		}
	}
}

func TestSimulationPauseAndPlaybackChangeKeepCreditButResetEntry(t *testing.T) {
	hour := time.Date(2026, 10, 15, 19, 0, 0, 0, time.UTC)
	got, err := SimulatePlayback(SimulationRequest{Order: Order{StartsAt: hour, EndsAt: hour.Add(3 * time.Hour)}, PriorCycleSeconds: 50 * 60, Segments: []SimulationSegment{
		{PlaybackKey: "movie", StartsAt: hour, EndsAt: hour.Add(5 * time.Minute), State: "PLAYING", Foreground: true},
		{PlaybackKey: "movie", StartsAt: hour.Add(5 * time.Minute), EndsAt: hour.Add(25 * time.Minute), State: "PAUSED", Foreground: true},
		{PlaybackKey: "channel", StartsAt: hour.Add(25 * time.Minute), EndsAt: hour.Add(50 * time.Minute), State: "PLAYING", Foreground: true},
	}}, Policy{IntervalSeconds: 3600, EntryGraceSeconds: 120}, domain.Campaign{Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, DisplaySeconds: 10})
	if err != nil || got.FrequencyDueAt == nil || !got.FrequencyDueAt.Equal(hour.Add(30*time.Minute)) || got.EarliestPresentationAt == nil || !got.EarliestPresentationAt.Equal(hour.Add(30*time.Minute)) {
		t.Fatalf("paused time was credited or channel change lost credit: %+v %v", got, err)
	}
}

func TestSimulationRejectsOverlappingSegments(t *testing.T) {
	hour := time.Date(2026, 10, 15, 19, 0, 0, 0, time.UTC)
	_, err := SimulatePlayback(SimulationRequest{Order: Order{StartsAt: hour, EndsAt: hour.Add(time.Hour)}, Segments: []SimulationSegment{
		{PlaybackKey: "a", StartsAt: hour, EndsAt: hour.Add(time.Minute), State: "PLAYING", Foreground: true},
		{PlaybackKey: "b", StartsAt: hour.Add(30 * time.Second), EndsAt: hour.Add(2 * time.Minute), State: "PLAYING", Foreground: true},
	}}, Policy{IntervalSeconds: 3600, EntryGraceSeconds: 120}, domain.Campaign{})
	if err == nil {
		t.Fatal("accepted overlapping playback")
	}
}

func TestSimulationReducedIntervalCreatesOpportunityWithinPurchasedHour(t *testing.T) {
	hour := time.Date(2026, 10, 15, 19, 0, 0, 0, time.FixedZone("Lima", -5*3600))
	got, err := SimulatePlayback(SimulationRequest{
		Order: Order{StartsAt: hour, EndsAt: hour.Add(time.Hour)}, PriorCycleSeconds: 20 * 60,
		Segments: []SimulationSegment{{PlaybackKey: "tv", StartsAt: hour.Add(40 * time.Minute), EndsAt: hour.Add(2 * time.Hour), State: "PLAYING", Foreground: true}},
	}, Policy{IntervalSeconds: 1800, EntryGraceSeconds: 120}, domain.Campaign{Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, DisplaySeconds: 10})
	if err != nil || !got.WithinSoldWindow || got.EarliestPresentationAt == nil || !got.EarliestPresentationAt.Equal(hour.Add(50*time.Minute)) {
		t.Fatalf("30-minute setting did not change opportunity: %+v %v", got, err)
	}
}

func TestSimulationAppliesReducedPolicyToUnservedCycle(t *testing.T) {
	hour := time.Date(2026, 10, 18, 8, 0, 0, 0, time.UTC)
	req := SimulationRequest{Order: Order{StartsAt: hour, EndsAt: hour.Add(time.Hour)}, PriorCycleSeconds: 1200, CycleIntervalSeconds: 3600, PolicyIntervalSeconds: 1800, Segments: []SimulationSegment{{PlaybackKey: "tv", StartsAt: hour.Add(40 * time.Minute), EndsAt: hour.Add(2 * time.Hour), State: "PLAYING", Foreground: true}}}
	got, err := SimulatePlayback(req, Policy{IntervalSeconds: 3600, EntryGraceSeconds: 120}, domain.Campaign{Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, DisplaySeconds: 10})
	if err != nil || got.IntervalSeconds != 1800 || got.EarliestPresentationAt == nil || !got.EarliestPresentationAt.Equal(hour.Add(50*time.Minute)) {
		t.Fatalf("%+v %v", got, err)
	}
}
