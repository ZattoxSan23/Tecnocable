package delivery

import (
	"context"
	"testing"
	"time"
)

func TestWithdrawOrderKeepsHistoryAndReleasesFutureReservations(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	hour := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = hour, hour.Add(2*time.Hour)
	o.AllowedHours = []time.Time{hour}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	preview, err := s.PreviewWithdrawal(context.Background(), o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Hours != 1 || preview.Parts != 1 {
		t.Fatalf("wrong withdrawal impact %+v", preview)
	}
	_, err = s.db.Exec(context.Background(), `UPDATE ad_orders SET confirmed=1 WHERE id=$1`, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.WithdrawOrder(context.Background(), o.ID, o.Version, "test"); err != nil {
		t.Fatal(err)
	}
	var status string
	var confirmed, owned int
	var withdrawn bool
	if err = s.db.QueryRow(context.Background(), `SELECT status,confirmed,withdrawn_at IS NOT NULL FROM ad_orders WHERE id=$1`, o.ID).Scan(&status, &confirmed, &withdrawn); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1`, o.ID).Scan(&owned); err != nil {
		t.Fatal(err)
	}
	if status != "CANCELED" || confirmed != 1 || owned != 0 || !withdrawn {
		t.Fatalf("status=%s confirmed=%d owned=%d withdrawn=%v", status, confirmed, owned, withdrawn)
	}
}
