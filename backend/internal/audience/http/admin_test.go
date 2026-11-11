package http

import (
	nethttp "net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAdminRangeLimits(t *testing.T) {
	now := time.Date(2026, 9, 26, 20, 0, 0, 0, time.UTC)
	for _, path := range []string{"/v1/admin/audience/timeseries?from=2026-08-01T00:00:00Z&to=2026-09-26T00:00:00Z", "/v1/admin/audience/timeseries?from=bad&to=2026-09-26T00:00:00Z", "/v1/admin/audience/timeseries?from=2026-09-26T20:00:00Z&to=2026-09-27T00:00:00Z", "/v1/admin/audience/timeseries?from=2024-09-25T00:00:00Z&to=2024-09-26T00:00:00Z"} {
		req := httptest.NewRequest(nethttp.MethodGet, path, nil)
		if _, _, err := parseRange(req, now); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
}

func TestAdminRangeReportsEffectiveHourBuckets(t *testing.T) {
	now := time.Date(2026, 9, 26, 13, 30, 0, 0, time.UTC)
	cases := []struct {
		query    string
		from, to time.Time
	}{
		{"?from=2026-09-26T10:30:00Z&to=2026-09-26T11:15:00Z", time.Date(2026, 9, 26, 10, 0, 0, 0, time.UTC), time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)},
		{"?from=2026-09-26T12:15:00Z&to=2026-09-26T13:20:00Z", time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC), now},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(nethttp.MethodGet, "/v1/admin/audience/timeseries"+tc.query, nil)
		from, to, err := parseRange(req, now)
		if err != nil || !from.Equal(tc.from) || !to.Equal(tc.to) {
			t.Fatalf("query=%s from=%v to=%v err=%v", tc.query, from, to, err)
		}
	}
}
