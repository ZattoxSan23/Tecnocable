package delivery

import (
	"testing"
	"time"

	"tecnocable-go/backend/internal/advertising/domain"
)

func TestAssessWindowRequiresTimeForAuthorizationAndDisplay(t *testing.T) {
	hour := time.Date(2026, 10, 15, 19, 0, 0, 0, time.FixedZone("Lima", -5*3600))
	order := Order{StartsAt: hour, EndsAt: hour.Add(time.Hour), AllowedHours: []time.Time{hour}}
	campaign := domain.Campaign{Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, DisplaySeconds: 10}
	for _, tc := range []struct {
		name    string
		at      time.Time
		allowed bool
		reason  string
	}{
		{"enough time", hour.Add(59*time.Minute + 34*time.Second), true, "WINDOW_OPEN"},
		{"exact boundary", hour.Add(59*time.Minute + 35*time.Second), false, "INSUFFICIENT_WINDOW_TIME"},
		{"too late", hour.Add(59*time.Minute + 45*time.Second), false, "INSUFFICIENT_WINDOW_TIME"},
		{"outside sold hour", hour.Add(time.Hour), false, "OUTSIDE_WINDOW"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := AssessWindow(tc.at, order, campaign, 0)
			if got.Allowed != tc.allowed || got.Reason != tc.reason {
				t.Fatalf("got %+v, want allowed=%v reason=%s", got, tc.allowed, tc.reason)
			}
		})
	}
}

func TestAssessWindowHonorsMaterialAndSelectedHours(t *testing.T) {
	hour := time.Date(2026, 10, 15, 19, 0, 0, 0, time.UTC)
	order := Order{StartsAt: hour, EndsAt: hour.Add(2 * time.Hour), AllowedHours: []time.Time{hour.Add(time.Hour)}}
	campaign := domain.Campaign{Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, DisplaySeconds: 10}
	if got := AssessWindow(hour.Add(time.Minute), order, campaign, 0); got.Reason != "OUTSIDE_WINDOW" {
		t.Fatalf("excluded hour: %+v", got)
	}
	campaign.EndsAt = hour.Add(time.Hour + 20*time.Second)
	if got := AssessWindow(hour.Add(time.Hour+time.Second), order, campaign, 0); got.Reason != "INSUFFICIENT_WINDOW_TIME" {
		t.Fatalf("material ends too soon: %+v", got)
	}
}
