package domain

import (
	"slices"
	"time"
)

// PlaybackWindowAvailable reports whether a commercial order has at least one
// start time that can finish authorization and display within its campaign,
// order, and sold clock-hour windows.
func (c Campaign) PlaybackWindowAvailable(starts, ends time.Time) bool {
	if !c.Published || !slices.Contains(c.Placements, PlacementPlayback) || c.DisplaySeconds < 3 || c.DisplaySeconds > 30 {
		return false
	}
	if !c.StartsAt.IsZero() && c.StartsAt.After(starts) {
		starts = c.StartsAt
	}
	if !c.EndsAt.IsZero() && c.EndsAt.Before(ends) {
		ends = c.EndsAt
	}
	needed := time.Duration(15+c.DisplaySeconds) * time.Second
	if !starts.Add(needed).Before(ends) {
		return false
	}
	location, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return false
	}
	local := starts.In(location)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	for i := 0; i < 8 && day.Before(ends); i++ { // A weekly schedule repeats; never scan a long order minute by minute.
		if len(c.ActiveDays) == 0 || slices.Contains(c.ActiveDays, day.Weekday()) {
			startMinute, endMinute := c.DailyStartMinute, c.DailyEndMinute
			if startMinute == 0 && endMinute == 0 { // Legacy unrestricted schedule.
				endMinute = 1440
			}
			dayStart := time.Date(day.Year(), day.Month(), day.Day(), startMinute/60, startMinute%60, 0, 0, location)
			dayEnd := time.Date(day.Year(), day.Month(), day.Day(), endMinute/60, endMinute%60, 0, 0, location)
			windowStart, windowEnd := starts, ends
			if dayStart.After(windowStart) {
				windowStart = dayStart
			}
			if dayEnd.Before(windowEnd) {
				windowEnd = dayEnd
			}
			for hour := windowStart.Truncate(time.Hour); hour.Before(windowEnd); hour = hour.Add(time.Hour) {
				candidate, limit := windowStart, windowEnd
				if hour.After(candidate) {
					candidate = hour
				}
				if nextHour := hour.Add(time.Hour); nextHour.Before(limit) {
					limit = nextHour
				}
				latestEnd := candidate.Add(needed)
				if latestEnd.Before(limit) && c.Matches(candidate, PlacementPlayback, c.MaturityLevel) && c.Matches(latestEnd, PlacementPlayback, c.MaturityLevel) {
					return true
				}
			}
		}
		day = day.AddDate(0, 0, 1)
	}
	return false
}
