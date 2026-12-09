package delivery

import (
	"time"

	"tecnocable-go/backend/internal/advertising/domain"
)

const authorizationMargin = 15 * time.Second

type WindowDecision struct {
	Allowed bool
	Reason  string
	EndsAt  time.Time
}

// AssessWindow applies the same strict clock-hour and material cutoff used
// when the TV authorizes an already selected opportunity.
func AssessWindow(now time.Time, order Order, campaign domain.Campaign, maturity int) WindowDecision {
	hour := now.Truncate(time.Hour)
	end := hour.Add(time.Hour)
	if order.EndsAt.Before(end) {
		end = order.EndsAt
	}
	if !campaign.EndsAt.IsZero() && campaign.EndsAt.Before(end) {
		end = campaign.EndsAt
	}
	decision := WindowDecision{Reason: "OUTSIDE_WINDOW", EndsAt: end}
	if now.Before(order.StartsAt) || !now.Before(order.EndsAt) {
		return decision
	}
	if len(order.AllowedHours) != 0 {
		found := false
		for _, allowed := range order.AllowedHours {
			if allowed.Equal(hour) {
				found = true
				break
			}
		}
		if !found {
			return decision
		}
	}
	if campaign.DisplaySeconds < 3 || campaign.DisplaySeconds > 30 {
		decision.Reason = "INVALID_MATERIAL"
		return decision
	}
	if !campaign.Matches(now, domain.PlacementPlayback, maturity) {
		decision.Reason = "CAMPAIGN_NOT_ELIGIBLE"
		return decision
	}
	latest := now.Add(authorizationMargin + time.Duration(campaign.DisplaySeconds)*time.Second)
	if !latest.Before(end) || !campaign.Matches(latest, domain.PlacementPlayback, maturity) {
		decision.Reason = "INSUFFICIENT_WINDOW_TIME"
		return decision
	}
	decision.Allowed = true
	decision.Reason = "WINDOW_OPEN"
	return decision
}
