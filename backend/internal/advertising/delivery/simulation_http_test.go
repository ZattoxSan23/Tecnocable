package delivery

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestSimulationHTTPIsReadOnlyAndRespectsAdminPermission(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	prepareEngine(t, s)
	hour := o.StartsAt
	o.EndsAt = hour.Add(time.Hour)
	req := SimulationRequest{Order: o, PriorCycleSeconds: 20 * 60, Segments: []SimulationSegment{{PlaybackKey: "tv", StartsAt: hour.Add(40 * time.Minute), EndsAt: hour.Add(2 * time.Hour), State: "PLAYING", Foreground: true}}}
	var before, after int
	if err := s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_delivery_opportunities`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	rec := reportingRequest(t, "POST", "/v1/admin/ads/simulate", req, "CONTENT_MANAGER", http.HandlerFunc((Handler{Store: s}).Simulate))
	if rec.Code != 200 {
		t.Fatalf("simulate: %d %s", rec.Code, rec.Body.String())
	}
	var result SimulationResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.FrequencyDueAt == nil || result.WithinSoldWindow {
		t.Fatalf("bad result: %+v %v", result, err)
	}
	if err := s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_delivery_opportunities`).Scan(&after); err != nil || after != before {
		t.Fatalf("simulation wrote opportunities: before=%d after=%d err=%v", before, after, err)
	}
	denied := reportingRequest(t, "POST", "/v1/admin/ads/simulate", req, "SUPPORT", http.HandlerFunc((Handler{Store: s}).Simulate))
	if denied.Code != 403 {
		t.Fatalf("unauthorized simulation: %d", denied.Code)
	}
}
