package delivery

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCompileSaleSchedule(t *testing.T) {
	for _, tc := range []struct {
		name, first, last string
		windows           []ScheduleWindow
		exceptions        []string
		count             int
		start, end        string
	}{
		{"one day", "2026-10-18", "2026-10-18", []ScheduleWindow{{8, 9}}, nil, 1, "2026-10-18T13:00:00Z", "2026-10-18T14:00:00Z"},
		{"overnight", "2026-10-18", "2026-10-18", []ScheduleWindow{{23, 1}}, nil, 2, "2026-10-19T04:00:00Z", "2026-10-19T06:00:00Z"},
		{"exclude spill", "2026-10-18", "2026-10-18", []ScheduleWindow{{23, 1}}, []string{"2026-10-19"}, 1, "2026-10-19T04:00:00Z", "2026-10-19T05:00:00Z"},
		{"deduplicate", "2026-10-18", "2026-10-18", []ScheduleWindow{{8, 10}, {9, 11}}, nil, 3, "2026-10-18T13:00:00Z", "2026-10-18T16:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := ScheduleDraftV2{Version: 2, Timezone: "America/Lima", FirstDate: tc.first, LastDate: tc.last, Days: []int{0, 1, 2, 3, 4, 5, 6}, Windows: tc.windows, Exceptions: tc.exceptions}
			got, err := CompileSaleSchedule(d)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.AllowedHours) != tc.count || got.StartsAt.Format(time.RFC3339) != tc.start || got.EndsAt.Format(time.RFC3339) != tc.end {
				t.Fatalf("unexpected %+v", got)
			}
			raw, _ := json.Marshal(d)
			o := Order{StartsAt: got.StartsAt, EndsAt: got.EndsAt, AllowedHours: got.AllowedHours, ScheduleRule: raw}
			if err = validateScheduleRule(o); err != nil {
				t.Fatal(err)
			}
			o.AllowedHours = nil
			if err = validateScheduleRule(o); err == nil {
				t.Fatal("accepted forged hours")
			}
		})
	}
}

func TestCompileScheduleRejectsInvalidOrEmpty(t *testing.T) {
	for _, d := range []ScheduleDraftV2{
		{Version: 2, Timezone: "America/Lima", FirstDate: "2026-02-30", LastDate: "2026-03-01", Days: []int{0}, Windows: []ScheduleWindow{{8, 9}}},
		{Version: 2, Timezone: "America/Lima", FirstDate: "2026-10-18", LastDate: "2026-10-18", Days: []int{1}, Windows: []ScheduleWindow{{8, 9}}},
		{Version: 2, Timezone: "America/Lima", FirstDate: "2026-10-18", LastDate: "2026-10-18", Days: []int{0}, Windows: []ScheduleWindow{{8, 8}}},
	} {
		if _, err := CompileSaleSchedule(d); err == nil {
			t.Fatalf("accepted %+v", d)
		}
	}
}

func TestCompileAnnualScheduleBounds(t *testing.T) {
	d := ScheduleDraftV2{Version: 2, Timezone: "America/Lima", FirstDate: "2028-01-01", LastDate: "2028-12-31", Days: []int{0, 1, 2, 3, 4, 5, 6}, Windows: []ScheduleWindow{{0, 24}}}
	got, err := CompileSaleSchedule(d)
	if err != nil || len(got.AllowedHours) != 8784 {
		t.Fatalf("annual hours=%d %v", len(got.AllowedHours), err)
	}
	d.LastDate = "2029-01-01"
	if _, err = CompileSaleSchedule(d); err == nil {
		t.Fatal("accepted 367 days")
	}
}
