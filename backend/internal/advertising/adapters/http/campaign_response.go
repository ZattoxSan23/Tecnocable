package http

import (
	"time"

	"tecnocable-go/backend/internal/advertising/domain"
)

type campaignPayload struct {
	ID                 string             `json:"id"`
	Name               string             `json:"name"`
	AssetID            string             `json:"asset_id"`
	AssetURL           string             `json:"asset_url"`
	AltText            string             `json:"alt_text"`
	Published          bool               `json:"published"`
	Placements         []domain.Placement `json:"placements"`
	Targets            []domain.Target    `json:"targets"`
	Priority           int                `json:"priority"`
	MaturityLevel      int                `json:"maturity_level"`
	HeightFraction     float64            `json:"height_fraction"`
	StartsAt           *time.Time         `json:"starts_at,omitempty"`
	EndsAt             *time.Time         `json:"ends_at,omitempty"`
	Timezone           string             `json:"timezone"`
	ActiveDays         []time.Weekday     `json:"active_days"`
	DailyStartMinute   int                `json:"daily_start_minute"`
	DailyEndMinute     int                `json:"daily_end_minute"`
	DisplaySeconds     int                `json:"display_seconds"`
	RepeatAfterSeconds int                `json:"repeat_after_seconds"`
}

func campaignResponse(campaign domain.Campaign) campaignPayload {
	result := campaignPayload{
		ID: campaign.ID, Name: campaign.Name, AssetID: campaign.AssetID, AssetURL: campaign.AssetURL,
		AltText: campaign.AltText, Published: campaign.Published, Placements: campaign.Placements,
		Targets: campaign.Targets, Priority: campaign.Priority, MaturityLevel: campaign.MaturityLevel,
		HeightFraction: campaign.EffectiveHeightFraction(),
		Timezone:       campaign.Timezone, ActiveDays: nonNilWeekdays(campaign.ActiveDays), DailyStartMinute: campaign.DailyStartMinute,
		DailyEndMinute: campaign.DailyEndMinute, DisplaySeconds: campaign.DisplaySeconds,
		RepeatAfterSeconds: campaign.RepeatAfterSeconds,
	}
	if !campaign.StartsAt.IsZero() {
		result.StartsAt = &campaign.StartsAt
	}
	if !campaign.EndsAt.IsZero() {
		result.EndsAt = &campaign.EndsAt
	}
	return result
}

func nonNilWeekdays(days []time.Weekday) []time.Weekday {
	if days == nil {
		return []time.Weekday{}
	}
	return days
}

func campaignResponses(campaigns []domain.Campaign) []campaignPayload {
	items := make([]campaignPayload, 0, len(campaigns))
	for _, campaign := range campaigns {
		items = append(items, campaignResponse(campaign))
	}
	return items
}
