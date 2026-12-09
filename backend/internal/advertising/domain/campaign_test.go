package domain

import (
	"testing"
	"time"
)

func TestCampaignMatchesWeeklyWindowAndAudience(t *testing.T) {
	campaign := Campaign{
		Published:        true,
		Placements:       []Placement{PlacementPlayback},
		MaturityLevel:    13,
		StartsAt:         time.Date(2026, 9, 21, 0, 0, 0, 0, time.UTC),
		EndsAt:           time.Date(2026, 9, 28, 0, 0, 0, 0, time.UTC),
		Timezone:         "America/Lima",
		ActiveDays:       []time.Weekday{time.Monday},
		DailyStartMinute: 18 * 60,
		DailyEndMinute:   23 * 60,
	}

	inside := time.Date(2026, 9, 21, 21, 30, 0, 0, time.UTC) // Monday 16:30 Lima is outside
	if campaign.Matches(inside, PlacementPlayback, 13) {
		t.Fatal("campaign matched before its configured Lima time window")
	}

	inside = time.Date(2026, 9, 22, 0, 30, 0, 0, time.UTC) // Monday 19:30 Lima
	if !campaign.Matches(inside, PlacementPlayback, 13) {
		t.Fatal("campaign did not match its configured weekly window")
	}
	if campaign.Matches(inside, PlacementCatalog, 13) {
		t.Fatal("campaign matched an unconfigured placement")
	}
	if campaign.Matches(inside, PlacementPlayback, 7) {
		t.Fatal("campaign matched a profile below its maturity level")
	}
}

func TestTargetSpecificityPrefersSeasonOverSeriesAndGlobal(t *testing.T) {
	context := Context{SeriesID: "series-1", SeasonID: "season-1", EpisodeID: "episode-1"}
	global := Campaign{Targets: []Target{{Type: TargetGlobal}}}
	series := Campaign{Targets: []Target{{Type: TargetSeries, ID: "series-1"}}}
	season := Campaign{Targets: []Target{{Type: TargetSeason, ID: "season-1"}}}

	if got := season.Specificity(context); got <= series.Specificity(context) || got <= global.Specificity(context) {
		t.Fatalf("season specificity=%d, series=%d, global=%d", got, series.Specificity(context), global.Specificity(context))
	}
}
