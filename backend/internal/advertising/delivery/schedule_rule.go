package delivery

import (
	"encoding/json"
	"time"
)

type scheduleRule struct {
	Days    []int `json:"days"`
	Windows []struct {
		Start int `json:"start"`
		End   int `json:"end"`
	} `json:"windows"`
	Exceptions []string `json:"exceptions"`
}

// validateScheduleRule makes the persisted rule and explicit allowed hours agree.
func validateScheduleRule(o Order) error {
	if len(o.ScheduleRule) == 0 || string(o.ScheduleRule) == "null" {
		return nil
	}
	var rule scheduleRule
	var versioned ScheduleDraftV2
	if err := json.Unmarshal(o.ScheduleRule, &versioned); err != nil {
		return ErrInvalid
	}
	if versioned.Version != 0 {
		if versioned.Version != 2 {
			return ErrInvalid
		}
		compiled, err := CompileSaleSchedule(versioned)
		if err != nil {
			return err
		}
		if !compiled.StartsAt.Equal(o.StartsAt) || !compiled.EndsAt.Equal(o.EndsAt) || len(compiled.AllowedHours) != len(o.AllowedHours) {
			return ErrInvalid
		}
		for i, hour := range compiled.AllowedHours {
			if !hour.Equal(o.AllowedHours[i]) {
				return ErrInvalid
			}
		}
		return nil
	}
	if err := json.Unmarshal(o.ScheduleRule, &rule); err != nil {
		return ErrInvalid
	}
	if len(rule.Days) == 0 || len(rule.Windows) == 0 || len(rule.Windows) > 12 {
		return ErrInvalid
	}
	days := map[int]bool{}
	for _, day := range rule.Days {
		if day < 0 || day > 6 || days[day] {
			return ErrInvalid
		}
		days[day] = true
	}
	for _, w := range rule.Windows {
		if w.Start < 0 || w.Start > 23 || w.End < 1 || w.End > 24 || w.Start == w.End {
			return ErrInvalid
		}
	}
	exceptions := map[string]bool{}
	for _, date := range rule.Exceptions {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return ErrInvalid
		}
		exceptions[date] = true
	}
	loc, err := time.LoadLocation("America/Lima")
	if err != nil {
		return err
	}
	h := o.StartsAt.Truncate(time.Hour)
	if h.Before(o.StartsAt) {
		h = h.Add(time.Hour)
	}
	index := 0
	for ; !h.Add(time.Hour).After(o.EndsAt); h = h.Add(time.Hour) {
		local := h.In(loc)
		if exceptions[local.Format("2006-01-02")] {
			continue
		}
		day := int(local.Weekday())
		hour := local.Hour()
		selected := false
		for _, w := range rule.Windows {
			if w.End > w.Start {
				if days[day] && hour >= w.Start && hour < w.End {
					selected = true
				}
			} else if (days[day] && hour >= w.Start) || (days[(day+6)%7] && hour < w.End) {
				selected = true
			}
		}
		if !selected {
			continue
		}
		if index >= len(o.AllowedHours) || !o.AllowedHours[index].Equal(h) {
			return ErrInvalid
		}
		index++
	}
	if index != len(o.AllowedHours) {
		return ErrInvalid
	}
	return nil
}
