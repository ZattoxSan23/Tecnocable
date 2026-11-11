package domain

import (
	"slices"
	"time"
)

type Placement string

const (
	PlacementCatalog  Placement = "CATALOG"
	PlacementPlayback Placement = "PLAYBACK"
)

type TargetType string

const (
	TargetGlobal  TargetType = "GLOBAL"
	TargetSection TargetType = "SECTION"
	TargetChannel TargetType = "CHANNEL"
	TargetMovie   TargetType = "MOVIE"
	TargetSeries  TargetType = "SERIES"
	TargetSeason  TargetType = "SEASON"
	TargetEpisode TargetType = "EPISODE"
)

type Target struct {
	Type     TargetType `json:"type"`
	ID       string     `json:"id"`
	Section  string     `json:"section"`
	SeriesID string     `json:"series_id,omitempty"`
	SeasonID string     `json:"season_id,omitempty"`
}

type Context struct {
	Section   string
	ChannelID string
	MovieID   string
	SeriesID  string
	SeasonID  string
	EpisodeID string
}

type Campaign struct {
	ID                 string         `json:"id"`
	Name               string         `json:"name"`
	AssetID            string         `json:"asset_id"`
	AssetURL           string         `json:"asset_url"`
	AltText            string         `json:"alt_text"`
	Published          bool           `json:"published"`
	Placements         []Placement    `json:"placements"`
	Targets            []Target       `json:"targets"`
	Priority           int            `json:"priority"`
	MaturityLevel      int            `json:"maturity_level"`
	HeightFraction     float64        `json:"height_fraction"`
	StartsAt           time.Time      `json:"starts_at"`
	EndsAt             time.Time      `json:"ends_at"`
	Timezone           string         `json:"timezone"`
	ActiveDays         []time.Weekday `json:"active_days"`
	DailyStartMinute   int            `json:"daily_start_minute"`
	DailyEndMinute     int            `json:"daily_end_minute"`
	DisplaySeconds     int            `json:"display_seconds"`
	RepeatAfterSeconds int            `json:"repeat_after_seconds"`
}

func (campaign Campaign) EffectiveHeightFraction() float64 {
	if campaign.HeightFraction == 0 {
		return 0.125
	}
	return campaign.HeightFraction
}

func (campaign Campaign) Matches(now time.Time, placement Placement, profileMaturity int) bool {
	if !campaign.Published || !slices.Contains(campaign.Placements, placement) || profileMaturity < campaign.MaturityLevel {
		return false
	}
	if !campaign.StartsAt.IsZero() && now.Before(campaign.StartsAt) || !campaign.EndsAt.IsZero() && !now.Before(campaign.EndsAt) {
		return false
	}
	if len(campaign.ActiveDays) == 0 && campaign.DailyStartMinute == 0 && campaign.DailyEndMinute == 0 {
		return true
	}
	location, err := time.LoadLocation(campaign.Timezone)
	if err != nil {
		return false
	}
	local := now.In(location)
	if len(campaign.ActiveDays) > 0 && !slices.Contains(campaign.ActiveDays, local.Weekday()) {
		return false
	}
	minute := local.Hour()*60 + local.Minute()
	return minute >= campaign.DailyStartMinute && minute < campaign.DailyEndMinute
}

func (campaign Campaign) Specificity(context Context) int {
	best := -1
	for _, target := range campaign.Targets {
		var specificity int
		switch target.Type {
		case TargetGlobal:
			specificity = 0
		case TargetSection:
			if target.Section != context.Section {
				continue
			}
			specificity = 1
		case TargetSeries:
			if target.ID != context.SeriesID {
				continue
			}
			specificity = 2
		case TargetSeason:
			if target.ID != context.SeasonID {
				continue
			}
			specificity = 3
		case TargetChannel:
			if target.ID != context.ChannelID {
				continue
			}
			specificity = 4
		case TargetMovie:
			if target.ID != context.MovieID {
				continue
			}
			specificity = 4
		case TargetEpisode:
			if target.ID != context.EpisodeID {
				continue
			}
			specificity = 5
		default:
			continue
		}
		best = max(best, specificity)
	}
	return best
}
