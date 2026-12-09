package delivery

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestDiagnosticsUsesKnownCausesAndStatesUncertainty(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	now := o.StartsAt.Add(time.Hour)
	s.now = func() time.Time { return now }
	report, err := s.Diagnostics(context.Background(), o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if report.DeliveryStatus != "MEASUREMENT_UNAVAILABLE" || !hasReason(report.Reasons, "MEASUREMENT_UNAVAILABLE") {
		t.Fatalf("invented cause for no evidence: %+v", report)
	}
	if hasReason(report.Reasons, "NO_RECENT_ELIGIBLE_OPPORTUNITY") {
		t.Fatalf("absence of opportunities was mistaken for evidence: %+v", report)
	}
	_, err = s.db.Exec(context.Background(), `UPDATE ad_orders SET reserved=10 WHERE id=$1`, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	report, err = s.Diagnostics(context.Background(), o.ID)
	if err != nil || report.DeliveryStatus != "GOAL_RESERVED" || !hasReason(report.Reasons, "GOAL_RESERVED") {
		t.Fatalf("pending confirmations: %+v %v", report, err)
	}
	_, err = s.db.Exec(context.Background(), `UPDATE ad_orders SET reserved=0,confirmed=10,status='COMPLETED' WHERE id=$1`, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	report, err = s.Diagnostics(context.Background(), o.ID)
	if err != nil || report.DeliveryStatus != "COMPLETE" || !hasReason(report.Reasons, "GOAL_COMPLETE") {
		t.Fatalf("completed goal: %+v %v", report, err)
	}
}

func TestDiagnosticsExpiredPartial(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	s.now = func() time.Time { return o.EndsAt.Add(time.Minute) }
	report, err := s.Diagnostics(context.Background(), o.ID)
	if err != nil || report.DeliveryStatus != "EXPIRED_PARTIAL" || !hasReason(report.Reasons, "OUTSIDE_WINDOW") {
		t.Fatalf("expired partial: %+v %v", report, err)
	}
}
func TestDiagnosticsProvesMissingShareCapacityAndGlobalPause(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	s.now = func() time.Time { return o.StartsAt.Add(10 * time.Minute) }
	d, err := s.Diagnostics(ctx, o.ID)
	if err != nil || d.DeliveryStatus != "NO_CAPACITY" || !hasReason(d.Reasons, "NO_CAPACITY") {
		t.Fatalf("missing reservation %+v %v", d, err)
	}
	if _, err = s.db.Exec(ctx, `UPDATE ad_delivery_policy SET enabled=false WHERE id=true`); err != nil {
		t.Fatal(err)
	}
	d, err = s.Diagnostics(ctx, o.ID)
	if err != nil || !hasReason(d.Reasons, "GLOBAL_PAUSE") {
		t.Fatalf("global pause %+v %v", d, err)
	}
}

func TestDiagnosticsSeparatesCurrentMissingReservationFromNextReservedHour(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	current := o.StartsAt
	o.AllowedHours = []time.Time{current, current.Add(time.Hour)}
	if _, err := s.db.Exec(ctx, `UPDATE ad_orders SET allowed_hours=$2 WHERE id=$1`, o.ID, o.AllowedHours); err != nil {
		t.Fatal(err)
	}
	if err := s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{current.Add(time.Hour)}, Slots: 4}, "test"); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return current.Add(34 * time.Minute) }
	d, err := s.Diagnostics(ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if d.DeliveryStatus != "NO_CAPACITY" || d.OwnParts != 0 || d.NextReservedHour == nil || d.NextReservedParts != 4 {
		t.Fatalf("incorrect coverage: %+v", d)
	}
}

func TestDiagnosticsCallsReservedShareReadyWithoutClaimingPlayback(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	hour := o.StartsAt
	if err := s.Book(context.Background(), Booking{OrderID: o.ID, Hours: []time.Time{hour}, Slots: 4}, "test"); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return hour.Add(10 * time.Minute) }
	d, err := s.Diagnostics(context.Background(), o.ID)
	if err != nil || d.DeliveryStatus != "READY" || d.OwnParts != 4 || d.VisibleNow != 0 || d.ConfirmedToday != 0 {
		t.Fatalf("ready status %+v %v", d, err)
	}
}
func TestDiagnosticsDoesNotCallClosingShareHourReady(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	hour := o.StartsAt
	if err := s.Book(context.Background(), Booking{OrderID: o.ID, Hours: []time.Time{hour}, Slots: 4}, "test"); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return hour.Add(time.Hour - 15*time.Second) }
	d, err := s.Diagnostics(context.Background(), o.ID)
	if err != nil || d.DeliveryStatus != "INSUFFICIENT_WINDOW_TIME" || !hasReason(d.Reasons, "INSUFFICIENT_WINDOW_TIME") {
		t.Fatalf("closing reserved hour reported ready: %+v %v", d, err)
	}
}
func TestDiagnosticsHonorsAllowedHours(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	hour := o.StartsAt.Add(time.Hour)
	if _, err := s.db.Exec(ctx, `UPDATE ad_orders SET allowed_hours=$2 WHERE id=$1`, o.ID, []time.Time{hour}); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return o.StartsAt.Add(10 * time.Minute) }
	d, err := s.Diagnostics(ctx, o.ID)
	if err != nil || d.DeliveryStatus != "OUTSIDE_WINDOW" || !hasReason(d.Reasons, "OUTSIDE_WINDOW") {
		t.Fatalf("outside selected hours %+v %v", d, err)
	}
}
func TestDiagnosticsVolumeOwnCapacityIsUsable(t *testing.T) {
	for _, own := range []int{2, 4} {
		t.Run(fmt.Sprint(own), func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			o := seedOrder(t, s, "IMPRESSIONS", 10)
			hour := o.StartsAt
			s.now = func() time.Time { return hour.Add(10 * time.Minute) }
			if err := s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{hour}, Slots: own}, "admin"); err != nil {
				t.Fatal(err)
			}
			if own < 4 {
				other := seedOrder(t, s, "SHARE", 0)
				if err := s.Book(ctx, Booking{OrderID: other.ID, Hours: []time.Time{hour}, Slots: 4 - own}, "admin"); err != nil {
					t.Fatal(err)
				}
			}
			d, err := s.Diagnostics(ctx, o.ID)
			if err != nil || hasReason(d.Reasons, "NO_CAPACITY") {
				t.Fatalf("own capacity hidden %+v %v", d, err)
			}
		})
	}
}
func TestDiagnosticsUsesCurrentCampaignWindow(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	if _, err := s.db.Exec(ctx, `ALTER TABLE ad_campaigns ADD starts_at timestamptz`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(ctx, `UPDATE ad_campaigns SET starts_at=$2 WHERE id=$1`, o.CampaignID, o.StartsAt.Add(30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return o.StartsAt.Add(10 * time.Minute) }
	d, err := s.Diagnostics(ctx, o.ID)
	if err != nil || d.DeliveryStatus != "OUTSIDE_WINDOW" {
		t.Fatalf("future campaign reported current %+v %v", d, err)
	}
}
func hasReason(reasons []string, code string) bool {
	for _, r := range reasons {
		if r == code {
			return true
		}
	}
	return false
}
