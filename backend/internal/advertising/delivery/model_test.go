package delivery

import (
	"testing"
	"time"
)

func TestPolicyAllowsConfigurableFiveMinuteSteps(t *testing.T) {
	for _, seconds := range []int{0, 60, 299, 301, 14401, 86400} {
		if (Policy{IntervalSeconds: seconds, EntryGraceSeconds: 60, DefaultParts: 4}).Validate() == nil {
			t.Fatalf("accepted %d", seconds)
		}
	}
	for _, seconds := range []int{300, 600, 900, 1800, 3600, 7200, 10800, 14400} {
		if err := (Policy{IntervalSeconds: seconds, EntryGraceSeconds: 60, DefaultParts: 4}).Validate(); err != nil {
			t.Fatal(err)
		}
	}
}
func TestOrderRequiresExplicitQuotaAndDeadline(t *testing.T) {
	now := time.Now().UTC()
	order := Order{CampaignID: "9c43a2d7-580d-4000-a000-000000000001", Name: "400 perfiles", Advertiser: "Empresa", Mode: "REACH", Goal: 400, StartsAt: now, EndsAt: now.Add(time.Hour), Pace: "ASAP", Status: "DRAFT", PerProfileCap: 1, Currency: "PEN"}
	if err := order.Validate(); err != nil {
		t.Fatal(err)
	}
	order.Goal = 0
	if order.Validate() == nil {
		t.Fatal("accepted no quota")
	}
	order.Goal = 400
	order.EndsAt = now
	if order.Validate() == nil {
		t.Fatal("accepted empty window")
	}
}
func TestSlotsAreAlignedAndNeverMoreThanEight(t *testing.T) {
	now := time.Date(2026, 9, 26, 1, 0, 0, 0, time.UTC)
	if err := validateBooking(now, now.Add(time.Hour), 4); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 9} {
		if validateBooking(now, now.Add(time.Hour), n) == nil {
			t.Fatal("invalid slot count accepted")
		}
	}
	if validateBooking(now.Add(time.Minute), now.Add(time.Hour), 1) == nil {
		t.Fatal("unaligned accepted")
	}
}
func TestExplicitHoursRespect31DayHorizon(t *testing.T) {
	now := time.Date(2026, 9, 26, 1, 0, 0, 0, time.UTC)
	_, err := bookingHours(Booking{Slots: 1, Hours: []time.Time{now, now.Add(31 * 24 * time.Hour)}})
	if err == nil {
		t.Fatal("accepted hours spanning 31 days plus one hour")
	}
}
func TestEvenPacingNeverFrontLoadsEntireGoal(t *testing.T) {
	start := time.Date(2026, 9, 26, 0, 0, 0, 0, time.UTC)
	o := Order{Mode: "IMPRESSIONS", Goal: 400, Pace: "EVEN", StartsAt: start, EndsAt: start.Add(4 * time.Hour)}
	if got := o.AllowedBy(start.Add(time.Hour)); got != 100 {
		t.Fatalf("got %d", got)
	}
	o.Pace = "ASAP"
	if o.AllowedBy(start) != 400 {
		t.Fatal("ASAP did not allow target")
	}
}

func TestEffectiveCommercialOptions(t *testing.T) {
	for _, tc := range []struct {
		mode, pace, wantPace string
		cap, wantCap         int
	}{
		{"SHARE", "EVEN", "ASAP", 2, 2},
		{"REACH", "EVEN", "EVEN", 0, 1},
		{"REACH", "ASAP", "ASAP", 5, 1},
		{"IMPRESSIONS", "EVEN", "EVEN", 5, 5},
	} {
		o := Order{Mode: tc.mode, Pace: tc.pace, PerProfileCap: tc.cap}
		got := o.WithEffectiveCommercialOptions()
		if got.Pace != tc.wantPace || got.PerProfileCap != tc.wantCap {
			t.Fatalf("mode=%s got=%+v", tc.mode, got)
		}
		if o.Pace != tc.pace || o.PerProfileCap != tc.cap {
			t.Fatal("normalizing mutated the original")
		}
	}
}
