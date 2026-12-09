package delivery

import (
	"encoding/json"
	"testing"
	"time"
)

func TestScheduleRuleRejectsHoursOutsideSavedDays(t *testing.T) {
	start := time.Date(2026, 10, 5, 0, 0, 0, 0, time.FixedZone("Peru", -5*3600))
	o := Order{ScheduleRule: json.RawMessage(`{"days":[1],"windows":[{"start":18,"end":19}],"exceptions":[]}`), StartsAt: start, EndsAt: start.Add(48 * time.Hour), AllowedHours: []time.Time{start.Add(18 * time.Hour), start.Add(42 * time.Hour)}}
	if err := validateScheduleRule(o); err == nil {
		t.Fatal("accepted Tuesday despite Monday-only rule")
	}
	o.AllowedHours = o.AllowedHours[:1]
	if err := validateScheduleRule(o); err != nil {
		t.Fatal(err)
	}
}
