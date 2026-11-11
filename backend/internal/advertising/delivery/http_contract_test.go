package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	"tecnocable-go/backend/internal/auth/adapters/token"
	"testing"
	"time"
)

func TestScheduleAndWithdrawalHTTPContract(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	start := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = start, start.Add(2*time.Hour)
	o.AllowedHours = []time.Time{start}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	o.EndsAt = start.Add(3 * time.Hour)
	o.AllowedHours = []time.Time{start, start.Add(time.Hour)}
	h := Handler{Store: s}
	mux := nethttp.NewServeMux()
	mux.Handle("POST /v1/admin/ads/orders/{order_id}/schedule/preview", adminhttp.RequireAdmin(fixedAdminVerifier{})(nethttp.HandlerFunc(h.PreviewSchedule)))
	mux.Handle("PUT /v1/admin/ads/orders/{order_id}/schedule", adminhttp.RequireAdmin(fixedAdminVerifier{})(nethttp.HandlerFunc(h.ReprogramOrder)))
	mux.Handle("POST /v1/admin/ads/orders/{order_id}/withdraw", adminhttp.RequireAdmin(fixedAdminVerifier{})(nethttp.HandlerFunc(h.WithdrawOrder)))
	change := ScheduleChange{Order: o, Preserve: true, NewHourParts: 1, RequestID: "9526040a-5916-4238-a44c-3fb6d62aa414"}
	body, _ := json.Marshal(change)
	call := func(method, path string, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer test")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	path := "/v1/admin/ads/orders/" + o.ID
	preview := call("POST", path+"/schedule/preview", body)
	if preview.Code != 200 || !bytes.Contains(preview.Body.Bytes(), []byte(`"added_parts":1`)) {
		t.Fatalf("preview %d %s", preview.Code, preview.Body.String())
	}
	saved := call("PUT", path+"/schedule", body)
	if saved.Code != 200 {
		t.Fatalf("save %d %s", saved.Code, saved.Body.String())
	}
	var current Order
	if err = json.Unmarshal(saved.Body.Bytes(), &current); err != nil {
		t.Fatal(err)
	}
	withdrawBody, _ := json.Marshal(map[string]int{"expected_version": current.Version})
	withdrawn := call("POST", path+"/withdraw", withdrawBody)
	if withdrawn.Code != 200 {
		t.Fatalf("withdraw %d %s", withdrawn.Code, withdrawn.Body.String())
	}
}

type fixedAdminVerifier struct{}

func (fixedAdminVerifier) VerifyAdmin(string) (token.AccessIdentity, error) {
	return token.AccessIdentity{ID: "admin", Role: "SUPER_ADMIN"}, nil
}

func TestOrderDecoderAcceptsAnnualSchedule(t *testing.T) {
	hours := make([]time.Time, 8784)
	start := time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range hours {
		hours[i] = start.Add(time.Duration(i) * time.Hour)
	}
	body, err := json.Marshal(Order{AllowedHours: hours})
	if err != nil {
		t.Fatal(err)
	}
	if len(body) <= 64*1024 || len(body) > 256*1024 {
		t.Fatalf("fixture size %d", len(body))
	}
	r := httptest.NewRequest("POST", "/v1/admin/ads/orders", bytes.NewReader(body))
	w := httptest.NewRecorder()
	var parsed Order
	if !decodeOrder(w, r, &parsed) || len(parsed.AllowedHours) != len(hours) {
		t.Fatalf("annual schedule rejected: code %d hours %d", w.Code, len(parsed.AllowedHours))
	}
}
func TestCapabilitiesExposeScheduleBounds(t *testing.T) {
	s := testStore(t)
	h := Handler{Store: s}
	req := httptest.NewRequest("GET", "/v1/admin/ads/capabilities", nil)
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	adminhttp.RequireAdmin(fixedAdminVerifier{})(nethttp.HandlerFunc(h.Capabilities)).ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Playback struct {
			MinIntervalSeconds int `json:"min_interval_seconds"`
			MaxIntervalSeconds int `json:"max_interval_seconds"`
			IntervalStepSeconds int `json:"interval_step_seconds"`
		} `json:"playback"`
		Orders struct {
			MaxDurationDays  int `json:"max_duration_days"`
			MaxScheduleHours int `json:"max_schedule_hours"`
		} `json:"orders"`
		Inventory struct {
			MaxBookingDays  int `json:"max_booking_days"`
			MaxBookingHours int `json:"max_booking_hours"`
		} `json:"inventory"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Orders.MaxDurationDays != 366 || body.Orders.MaxScheduleHours != 8784 || body.Inventory.MaxBookingDays != 31 || body.Inventory.MaxBookingHours != 744 || body.Playback.MinIntervalSeconds != 300 || body.Playback.MaxIntervalSeconds != 14400 || body.Playback.IntervalStepSeconds != 300 {
		t.Fatalf("missing bounds %+v", body)
	}
}
func TestCheckOrderAcceptsAnnualScheduleBody(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	o.Status = "DRAFT"
	o.StartsAt = time.Now().UTC().Truncate(time.Hour).Add(time.Hour)
	o.EndsAt = o.StartsAt.Add(366 * 24 * time.Hour)
	o.AllowedHours = make([]time.Time, 8784)
	for i := range o.AllowedHours {
		o.AllowedHours[i] = o.StartsAt.Add(time.Duration(i) * time.Hour)
	}
	if err := o.Validate(); err != nil {
		t.Fatalf("fixture violates order validation: %v", err)
	}
	body, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) <= 64*1024 || len(body) > 256*1024 {
		t.Fatalf("fixture size %d", len(body))
	}
	req := httptest.NewRequest("POST", "/v1/admin/ads/orders/check", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	adminhttp.RequireAdmin(fixedAdminVerifier{})(nethttp.HandlerFunc((Handler{Store: s}).CheckOrder)).ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("annual check status %d: %s", rec.Code, rec.Body.String())
	}
}
