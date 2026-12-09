package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	"tecnocable-go/backend/internal/auth/adapters/token"
	"testing"
	"time"
)

func TestAnalyticsGlobalUniqueAndFilters(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	a := seedOrder(t, s, "IMPRESSIONS", 20)
	b := seedOrder(t, s, "IMPRESSIONS", 20)
	c := seedOrder(t, s, "IMPRESSIONS", 20)
	_, err := s.db.Exec(ctx, `UPDATE ad_orders SET advertiser='ACME INC' WHERE id=$1`, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(ctx, `UPDATE ad_orders SET advertiser=$2 WHERE id=$1`, b.ID, " ACME\u00a0INC ")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(ctx, `UPDATE ad_orders SET advertiser=$2 WHERE id=$1`, c.ID, "ACME\u2003INC")
	if err != nil {
		t.Fatal(err)
	}
	profile := uuid.NewString()
	start := time.Now().UTC().Add(-5 * time.Hour).Truncate(time.Hour)
	for i, order := range []Order{a, a, b, c} {
		id := uuid.NewString()
		_, err = s.db.Exec(ctx, `INSERT INTO ad_delivery_opportunities(id,cycle_id,profile_id,customer_ref,playback_id,order_id,campaign_id,state,created_at,expires_at,authorized_at,confirmed_at,display_seconds,asset_url,alt_text,height_fraction) VALUES($1,$2,$3,'customer',$4,$5,$6,'CONFIRMED',$7,$8,$7,$7,10,'asset','alt',0.2)`, id, uuid.NewString(), profile, uuid.NewString(), order.ID, order.CampaignID, start.Add(time.Duration(i)*time.Hour), start.Add(24*time.Hour))
		if err != nil {
			t.Fatal(err)
		}
	}
	report, err := s.Analytics(ctx, AnalyticsFilter{From: start, To: start.Add(4 * time.Hour), Advertiser: " acme\u00a0inc "})
	if err != nil {
		t.Fatal(err)
	}
	if report.Totals.Impressions != 4 || report.Totals.UniqueProfiles != 1 || report.Totals.BillableConfirmed != 4 || len(report.Points) != 4 {
		t.Fatalf("bad totals %+v", report)
	}
	filtered, err := s.Analytics(ctx, AnalyticsFilter{From: start, To: start.Add(4 * time.Hour), OrderID: b.ID})
	if err != nil {
		t.Fatal(err)
	}
	if filtered.Totals.Impressions != 1 || filtered.Totals.UniqueProfiles != 1 {
		t.Fatalf("bad order filter %+v", filtered.Totals)
	}
	outside, err := s.Analytics(ctx, AnalyticsFilter{From: start.Add(4 * time.Hour), To: start.Add(5 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if outside.Totals.Impressions != 0 {
		t.Fatalf("bad time filter %+v", outside.Totals)
	}
}

func TestAnalyticsSeparatesPendingAndExtra(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "IMPRESSIONS", 20)
	hour := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Hour)
	for _, state := range []string{"RESERVED", "AUTHORIZED", "UNCERTAIN", "EXTRA"} {
		var confirmed any
		if state == "EXTRA" {
			confirmed = hour
		}
		_, err := s.db.Exec(ctx, `INSERT INTO ad_delivery_opportunities(cycle_id,profile_id,customer_ref,playback_id,order_id,campaign_id,state,created_at,expires_at,authorized_at,confirmed_at,display_seconds,asset_url,alt_text,height_fraction) VALUES($1,$2,'customer',$3,$4,$5,$6,$7,$8,$7,$9,10,'asset','alt',0.2)`, uuid.NewString(), uuid.NewString(), uuid.NewString(), o.ID, o.CampaignID, state, hour, hour.Add(time.Hour), confirmed)
		if err != nil {
			t.Fatal(err)
		}
	}
	report, err := s.Analytics(ctx, AnalyticsFilter{From: hour, To: hour.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if report.Totals.Assigned != 4 || report.Totals.Reserved != 2 || report.Totals.Uncertain != 1 || report.Totals.Impressions != 1 || report.Totals.BillableConfirmed != 0 || report.Totals.Extra != 1 {
		t.Fatalf("totals %+v", report.Totals)
	}
}

type reportingVerifier struct{ role string }

func (v reportingVerifier) VerifyAdmin(string) (token.AccessIdentity, error) {
	return token.AccessIdentity{ID: "admin", Role: v.role}, nil
}
func reportingRequest(t *testing.T, method, path string, body any, role string, handler http.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	var input []byte
	if body != nil {
		input, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(input))
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	adminhttp.RequireAdmin(reportingVerifier{role})(handler).ServeHTTP(rec, req)
	return rec
}

func TestAnalyticsRejectsFutureAndOverlongRange(t *testing.T) {
	s := testStore(t)
	h := Handler{Store: s}
	now := time.Now().UTC()
	for _, query := range []string{"?from=" + now.Add(-time.Hour).Format(time.RFC3339) + "&to=" + now.Add(30*time.Minute).Format(time.RFC3339), "?from=" + now.Add(-32*24*time.Hour).Format(time.RFC3339) + "&to=" + now.Format(time.RFC3339), "?from=invalid"} {
		rec := reportingRequest(t, "GET", "/v1/admin/ads/analytics"+query, nil, "CONTENT_MANAGER", h.Analytics)
		if rec.Code != 400 {
			t.Fatalf("%s status %d", query, rec.Code)
		}
	}
}
func TestBusinessSettingsRoles(t *testing.T) {
	s := testStore(t)
	h := Handler{Store: s}
	b, err := s.BusinessSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	b.ExpectedVersion = b.Version
	if rec := reportingRequest(t, "GET", "/v1/admin/ads/business-settings", nil, "CONTENT_MANAGER", h.BusinessSettings); rec.Code != 200 {
		t.Fatalf("reader status %d", rec.Code)
	}
	if rec := reportingRequest(t, "PUT", "/v1/admin/ads/business-settings", b, "CONTENT_MANAGER", h.BusinessSettings); rec.Code != 403 {
		t.Fatalf("writer status %d", rec.Code)
	}
}
func TestAnalyticsCSVNotesNonAdditiveReach(t *testing.T) {
	s := testStore(t)
	h := Handler{Store: s}
	rec := reportingRequest(t, "GET", "/v1/admin/ads/analytics?format=csv", nil, "CONTENT_MANAGER", h.Analytics)
	if rec.Code != 200 || !bytes.Contains(rec.Body.Bytes(), []byte("perfiles_unicos_no_sumables")) {
		t.Fatalf("CSV status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestBusinessSettingsVersionAndValidation(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	initial, err := s.BusinessSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(initial.Dayparts) != 3 {
		t.Fatalf("default dayparts: %+v", initial)
	}
	original := seedOrder(t, s, "IMPRESSIONS", 5)
	next := initial
	next.ExpectedVersion = initial.Version
	next.Dayparts = []Daypart{{ID: "overnight", Name: "Noche", StartHour: 22, EndHour: 6}}
	saved, err := s.SetBusinessSettings(ctx, next, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Version != initial.Version+1 {
		t.Fatalf("version %+v", saved)
	}
	_, err = s.SetBusinessSettings(ctx, next, "admin")
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale: %v", err)
	}
	bad := saved
	bad.Dayparts[0].EndHour = 25
	if _, err = s.SetBusinessSettings(ctx, bad, "admin"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid: %v", err)
	}
	var orderVersion int
	if err = s.db.QueryRow(ctx, `SELECT version FROM ad_orders WHERE id=$1`, original.ID).Scan(&orderVersion); err != nil || orderVersion != original.Version {
		t.Fatalf("order changed %d %v", orderVersion, err)
	}
}

func TestOverviewCountsWholeDataset(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	a := seedOrder(t, s, "IMPRESSIONS", 5)
	_, err := s.db.Exec(ctx, `INSERT INTO ad_orders(campaign_id,name,advertiser,mode,goal,status,starts_at,ends_at,pace,per_profile_cap,price_minor) SELECT $1,'bulk','bulk','IMPRESSIONS',5,'PAUSED',now()-interval '1 hour',now()+interval '1 day','ASAP',0,0 FROM generate_series(1,1001)`, a.CampaignID)
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.Overview(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v.OrdersByStatus["PAUSED"] != 1001 || v.AffectedActiveOrders != 1 {
		t.Fatalf("overview %+v", v)
	}
}

func TestAdvertisersNormalizeWithoutChangingOrders(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	a := seedOrder(t, s, "IMPRESSIONS", 5)
	_, err := s.db.Exec(ctx, `UPDATE ad_orders SET advertiser=$2 WHERE id=$1`, a.ID, "  ACME\u00a0INC  ")
	if err != nil {
		t.Fatal(err)
	}
	b := seedOrder(t, s, "IMPRESSIONS", 5)
	_, err = s.db.Exec(ctx, `UPDATE ad_orders SET advertiser='ACME INC' WHERE id=$1`, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	c := seedOrder(t, s, "IMPRESSIONS", 5)
	_, err = s.db.Exec(ctx, `UPDATE ad_orders SET advertiser=$2 WHERE id=$1`, c.ID, "ACME\u2003INC")
	if err != nil {
		t.Fatal(err)
	}
	names, err := s.Advertisers(ctx, "acme", 25)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(names) != "[Acme Inc]" {
		t.Fatalf("names %v", names)
	}
	literal, err := s.Advertisers(ctx, "%", 25)
	if err != nil {
		t.Fatal(err)
	}
	if len(literal) != 0 {
		t.Fatalf("wildcard interpreted as search pattern: %v", literal)
	}
	var actual string
	err = s.db.QueryRow(ctx, `SELECT advertiser FROM ad_orders WHERE id=$1`, a.ID).Scan(&actual)
	if err != nil || actual != "  ACME\u00a0INC  " || b.ID == a.ID {
		t.Fatalf("rewrote original %q %v", actual, err)
	}
}
