package postgres

import (
	"testing"
	"time"

	"tecnocable-go/backend/internal/advertising/domain"
)

func TestCampaignEditMustKeepActiveOrderDeliverable(t *testing.T) {
	start := time.Date(2026, 9, 28, 23, 0, 0, 0, time.UTC) // Monday, 18:00 Lima.
	end := start.Add(2 * time.Hour)
	c := domain.Campaign{Published: true, Placements: []domain.Placement{domain.PlacementCatalog, domain.PlacementPlayback}, DisplaySeconds: 10, Timezone: "America/Lima", DailyStartMinute: 0, DailyEndMinute: 1440}
	if !campaignCompatibleWithOrder(c, start, end) {
		t.Fatal("compatible campaign rejected")
	}
	for _, edit := range []domain.Campaign{
		{Published: true, Placements: []domain.Placement{domain.PlacementCatalog}, DisplaySeconds: 10, Timezone: c.Timezone, DailyEndMinute: 1440},
		{Published: true, Placements: c.Placements, DisplaySeconds: 31, Timezone: c.Timezone, DailyEndMinute: 1440},
		{Published: false, Placements: c.Placements, DisplaySeconds: 10, Timezone: c.Timezone, DailyEndMinute: 1440},
		{Published: true, Placements: c.Placements, DisplaySeconds: 10, Timezone: c.Timezone, DailyEndMinute: 1440, StartsAt: end},
		{Published: true, Placements: c.Placements, DisplaySeconds: 10, Timezone: c.Timezone, DailyEndMinute: 1440, EndsAt: start},
		{Published: true, Placements: c.Placements, DisplaySeconds: 10, Timezone: c.Timezone, DailyStartMinute: 20 * 60, DailyEndMinute: 21 * 60},
		{Published: true, Placements: c.Placements, DisplaySeconds: 10, Timezone: c.Timezone, DailyStartMinute: 18 * 60, DailyEndMinute: 19 * 60, ActiveDays: []time.Weekday{time.Tuesday}},
		{Published: true, Placements: c.Placements, DisplaySeconds: 10, Timezone: c.Timezone, DailyStartMinute: 18 * 60, DailyEndMinute: 18*60 + 1, ActiveDays: []time.Weekday{time.Monday}, StartsAt: start.Add(55 * time.Second)},
	} {
		if campaignCompatibleWithOrder(edit, start, end) {
			t.Fatalf("incompatible edit allowed: %+v", edit)
		}
	}
	validWindow := c
	validWindow.ActiveDays = []time.Weekday{time.Monday}
	validWindow.DailyStartMinute = 18 * 60
	validWindow.DailyEndMinute = 19 * 60
	if !campaignCompatibleWithOrder(validWindow, start, end) {
		t.Fatal("matching weekly schedule rejected")
	}
	if campaignCompatibleWithOrder(c, start, start.Add(20*time.Second)) {
		t.Fatal("10-second banner needs 15-second startup allowance before order end")
	}
	hourEnd := start.Add(time.Hour)
	if campaignCompatibleWithOrder(c, hourEnd.Add(-15*time.Second), hourEnd.Add(15*time.Second)) {
		t.Fatal("startup and display cannot straddle a sold clock-hour boundary")
	}
	if !campaignCompatibleWithOrder(c, hourEnd.Add(-15*time.Second), hourEnd.Add(30*time.Second)) {
		t.Fatal("new clock-hour has room for startup and display")
	}
}
