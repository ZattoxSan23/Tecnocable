package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"
)

func TestReprogramAnnualScheduleCompletes(t *testing.T) {
	if os.Getenv("RUN_AD_ANNUAL_TEST") != "1" {
		t.Skip("set RUN_AD_ANNUAL_TEST=1")
	}
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = base, base.Add(time.Hour)
	o.AllowedHours = []time.Time{base}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	o.EndsAt = base.Add(366 * 24 * time.Hour)
	o.AllowedHours = make([]time.Time, 366*24)
	for i := range o.AllowedHours {
		o.AllowedHours[i] = base.Add(time.Duration(i) * time.Hour)
	}
	started := time.Now()
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Parts: 1, RequestID: "8259075d-a164-462a-a623-086475b91212"}, "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("8784 hours saved in %s", time.Since(started))
	var count int
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1`, o.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 8784 {
		t.Fatalf("reserved %d hours", count)
	}
}

func pauseOrderForEdit(t *testing.T, s *Store, o *Order) {
	t.Helper()
	if _, err := s.db.Exec(context.Background(), `UPDATE ad_orders SET status='PAUSED' WHERE id=$1`, o.ID); err != nil {
		t.Fatal(err)
	}
	o.Status = "PAUSED"
}

func TestScheduleRuleRoundTrip(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	day := s.now().UTC().Truncate(24 * time.Hour).Add(48 * time.Hour)
	o.StartsAt, o.EndsAt = day, day.Add(time.Hour)
	o.AllowedHours = []time.Time{day}
	local := day.Add(-5 * time.Hour)
	o.ScheduleRule = json.RawMessage(`{"days":[` + strconv.Itoa(int(local.Weekday())) + `],"windows":[{"start":` + strconv.Itoa(local.Hour()) + `,"end":` + strconv.Itoa(local.Hour()+1) + `}],"exceptions":[]}`)
	saved, err := s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	if err = json.Unmarshal(saved.ScheduleRule, &got); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(o.ScheduleRule, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lost schedule rule: %s", saved.ScheduleRule)
	}
}

func TestReprogramPreserveKeepsOwnReservationWithoutFillingNewHour(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = base, base.Add(2*time.Hour)
	o.AllowedHours = []time.Time{base}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	o.EndsAt = base.Add(3 * time.Hour)
	o.AllowedHours = []time.Time{base, base.Add(time.Hour)}
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, RequestID: "5b76891b-e95f-4123-862d-400f97c11be4"}, "test")
	if err != nil {
		t.Fatal(err)
	}
	var owned int
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1`, o.ID).Scan(&owned); err != nil {
		t.Fatal(err)
	}
	if owned != 1 {
		t.Fatalf("preserve allocated %d parts", owned)
	}
}

func TestReprogramPreserveAddsPartsOnlyToNewHours(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = base, base.Add(2*time.Hour)
	o.AllowedHours = []time.Time{base}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 2}, "test"); err != nil {
		t.Fatal(err)
	}
	o.EndsAt = base.Add(3 * time.Hour)
	o.AllowedHours = []time.Time{base, base.Add(time.Hour)}
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, NewHourParts: 1, RequestID: "cfdeceaf-f2e0-46c0-a9b5-e42e1b7ebda5"}, "test")
	if err != nil {
		t.Fatal(err)
	}
	var oldParts, newParts int
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1 AND hour=$2`, o.ID, base).Scan(&oldParts); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1 AND hour=$2`, o.ID, base.Add(time.Hour)).Scan(&newParts); err != nil {
		t.Fatal(err)
	}
	if oldParts != 2 || newParts != 1 {
		t.Fatalf("old=%d new=%d", oldParts, newParts)
	}
}

func TestSchedulePreviewCountsOwnCapacitySeparately(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = base, base.Add(2*time.Hour)
	o.AllowedHours = []time.Time{base}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	other := seedOrder(t, s, "SHARE", 0)
	if err = s.Book(context.Background(), Booking{OrderID: other.ID, Hours: []time.Time{base}, Slots: 3}, "test"); err != nil {
		t.Fatal(err)
	}
	preview, err := s.PreviewSchedule(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, NewHourParts: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Conflicts) != 0 || len(preview.Hours) != 1 || preview.Hours[0].OwnedParts != 1 || preview.Hours[0].AddParts != 0 {
		t.Fatalf("false conflict: %+v", preview)
	}
	if _, err = s.SetHourCapacity(context.Background(), base.Add(time.Hour), 6, 0, "test"); err != nil {
		t.Fatal(err)
	}
	o.EndsAt = base.Add(3 * time.Hour)
	o.AllowedHours = []time.Time{base, base.Add(time.Hour)}
	preview, err = s.PreviewSchedule(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, NewHourParts: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Hours) != 2 || preview.Hours[1].FreeParts != 6 || len(preview.Conflicts) != 0 {
		t.Fatalf("unmaterialized hour capacity: %+v", preview)
	}
}

func TestReprogramRejectsHoursAfterPublishedMaterialExpires(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = base, base.Add(time.Hour)
	o.AllowedHours = []time.Time{base}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(context.Background(), `ALTER TABLE ad_campaigns ADD COLUMN ends_at timestamptz`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(context.Background(), `UPDATE ad_campaigns SET ends_at=$2 WHERE id=$1`, o.CampaignID, base.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	o.EndsAt = base.Add(2 * time.Hour)
	o.AllowedHours = []time.Time{base, base.Add(time.Hour)}
	_, err = s.PreviewSchedule(context.Background(), o.ID, ScheduleChange{Order: o, Parts: 1})
	if !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("preview accepted expired material: %v", err)
	}
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Parts: 1, RequestID: "7154647c-f66c-4317-bc8c-5b6db14778ab"}, "test")
	if !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("material expiration accepted: %v", err)
	}
}

func TestReprogramOrderKeepsOwnedHoursAndAddsOnlyNewHours(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = base, base.Add(3*time.Hour)
	o.AllowedHours = []time.Time{base, base.Add(time.Hour)}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	other := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &other)
	other.StartsAt, other.EndsAt = o.StartsAt, o.EndsAt
	other.AllowedHours = o.AllowedHours
	other, err = s.SaveOrder(context.Background(), other.ID, other, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: other.ID, Hours: o.AllowedHours, Slots: 3}, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(context.Background(), `UPDATE ad_orders SET status='ACTIVE' WHERE id=$1`, o.ID); err != nil {
		t.Fatal(err)
	}
	o.Status = "ACTIVE"
	o.EndsAt = base.Add(4 * time.Hour)
	o.AllowedHours = []time.Time{base, base.Add(time.Hour), base.Add(2 * time.Hour)}
	got, err := s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Parts: 1, RequestID: "d27c1b15-6ee5-4b31-a5fa-12a77e501aca"}, "test")
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != o.Version+1 {
		t.Fatalf("version %d", got.Version)
	}
	var oldCount, newCount int
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1 AND hour=ANY($2)`, o.ID, []time.Time{base, base.Add(time.Hour)}).Scan(&oldCount); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1 AND hour=$2`, o.ID, base.Add(2*time.Hour)).Scan(&newCount); err != nil {
		t.Fatal(err)
	}
	if oldCount != 2 || newCount != 1 {
		t.Fatalf("owned old=%d new=%d", oldCount, newCount)
	}
	if _, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Parts: 1, RequestID: "d27c1b15-6ee5-4b31-a5fa-12a77e501aca"}, "test"); err != nil {
		t.Fatal(err)
	}
}

func TestReprogramOrderConflictRollsBackScheduleAndReservations(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = base, base.Add(2*time.Hour)
	o.AllowedHours = []time.Time{base}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	other := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &other)
	other.StartsAt, other.EndsAt = base, base.Add(3*time.Hour)
	other.AllowedHours = []time.Time{base.Add(time.Hour)}
	other, err = s.SaveOrder(context.Background(), other.ID, other, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: other.ID, Hours: other.AllowedHours, Slots: 4}, "test"); err != nil {
		t.Fatal(err)
	}
	o.EndsAt = base.Add(3 * time.Hour)
	o.AllowedHours = []time.Time{base, base.Add(time.Hour)}
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Parts: 1, RequestID: "477b6318-dcb8-4a46-bf42-3b3185b44876"}, "test")
	var conflict *BookingConflictError
	if !errors.As(err, &conflict) || len(conflict.Hours) != 1 {
		t.Fatalf("expected one conflicting hour, got %v", err)
	}
	var version, hours, owned int
	if err = s.db.QueryRow(context.Background(), `SELECT version,cardinality(allowed_hours) FROM ad_orders WHERE id=$1`, o.ID).Scan(&version, &hours); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1`, o.ID).Scan(&owned); err != nil {
		t.Fatal(err)
	}
	if version != o.Version || hours != 1 || owned != 1 {
		t.Fatalf("partial mutation version=%d hours=%d owned=%d", version, hours, owned)
	}
}

func TestReprogramMovesCurrentHourAndRemovesOldOperationalSlots(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := time.Now().UTC().Truncate(time.Hour)
	o.StartsAt, o.EndsAt = base.Add(-2*time.Hour), base.Add(2*time.Hour)
	o.AllowedHours = []time.Time{base.Add(-2 * time.Hour), base.Add(-time.Hour)}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 4}, "test"); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return base.Add(34 * time.Minute) }
	o.AllowedHours = []time.Time{base, base.Add(time.Hour)}
	preview, err := s.PreviewSchedule(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, AutoTransfer: true})
	if err != nil {
		t.Fatal(err)
	}
	if preview.ReleasedParts != 8 || preview.AddedParts != 8 || len(preview.Hours) != 2 {
		t.Fatalf("incorrect move preview: %+v", preview)
	}
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, AutoTransfer: true, RequestID: "c106060e-1532-4e8e-93f3-510cdf0fe457"}, "test")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		hour time.Time
		want int
	}{
		{base.Add(-2 * time.Hour), 0}, {base.Add(-time.Hour), 0}, {base, 4}, {base.Add(time.Hour), 4},
	} {
		var got int
		if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1 AND hour=$2`, o.ID, tc.hour).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("hour %s: got %d, want %d", tc.hour, got, tc.want)
		}
	}
}

func TestActiveShareScheduleCannotChangeThroughGenericPatch(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	oldHour := o.StartsAt.Add(time.Hour)
	if _, err := s.db.Exec(context.Background(), `UPDATE ad_orders SET allowed_hours=$2 WHERE id=$1`, o.ID, []time.Time{oldHour}); err != nil {
		t.Fatal(err)
	}
	if err := s.Book(context.Background(), Booking{OrderID: o.ID, Hours: []time.Time{oldHour}, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	o.AllowedHours = []time.Time{oldHour, oldHour.Add(time.Hour)}
	_, err := s.SaveOrder(context.Background(), o.ID, o, "test")
	if !errors.Is(err, ErrBookingScheduleLocked) {
		t.Fatalf("generic patch changed active schedule: %v", err)
	}
}

func TestReprogramAutoTransferMixedPartsMatchesLocalHour(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	oldHours := []time.Time{base, base.Add(time.Hour)}
	o.StartsAt, o.EndsAt = base, base.Add(27*time.Hour)
	o.AllowedHours = oldHours
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: oldHours[:1], Slots: 2}, "test"); err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: oldHours[1:], Slots: 4}, "test"); err != nil {
		t.Fatal(err)
	}
	o.AllowedHours = []time.Time{base.Add(24 * time.Hour), base.Add(25 * time.Hour)}
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, AutoTransfer: true, RequestID: uuid.NewString()}, "test")
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{2, 4} {
		var got int
		if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1 AND hour=$2`, o.ID, o.AllowedHours[i]).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("hour %d got %d want %d", i, got, want)
		}
	}
}

func TestReprogramReleasesUnstartedOpportunityButKeepsAuthorized(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := time.Now().UTC().Truncate(time.Hour)
	o.StartsAt, o.EndsAt = base, base.Add(2*time.Hour)
	o.AllowedHours = []time.Time{base}
	var err error
	o, err = s.SaveOrder(ctx, o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(ctx, Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	ids := []string{uuid.NewString(), uuid.NewString()}
	for i, state := range []string{"RESERVED", "AUTHORIZED"} {
		var auth any
		if state == "AUTHORIZED" {
			auth = base.Add(30 * time.Minute)
		}
		_, err = s.db.Exec(ctx, `INSERT INTO ad_delivery_opportunities(id,cycle_id,profile_id,customer_ref,playback_id,order_id,campaign_id,state,expires_at,authorized_at,display_seconds,asset_url,alt_text,height_fraction,created_at) VALUES($1,$2,$3,'customer',$4,$5,$6,$7,$8,$9,10,'/asset','anuncio',0.2,$10)`, ids[i], uuid.NewString(), uuid.NewString(), uuid.NewString(), o.ID, o.CampaignID, state, base.Add(time.Hour), auth, base.Add(30*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.db.Exec(ctx, `UPDATE ad_orders SET reserved=2 WHERE id=$1`, o.ID); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return base.Add(34 * time.Minute) }
	o.AllowedHours = []time.Time{base.Add(time.Hour)}
	_, err = s.ReprogramOrder(ctx, o.ID, ScheduleChange{Order: o, Parts: 1, RequestID: uuid.NewString()}, "test")
	if err != nil {
		t.Fatal(err)
	}
	var released, authorized string
	if err = s.db.QueryRow(ctx, `SELECT state FROM ad_delivery_opportunities WHERE id=$1`, ids[0]).Scan(&released); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow(ctx, `SELECT state FROM ad_delivery_opportunities WHERE id=$1`, ids[1]).Scan(&authorized); err != nil {
		t.Fatal(err)
	}
	if released != "RELEASED" || authorized != "AUTHORIZED" {
		t.Fatalf("states %s %s", released, authorized)
	}
}

func TestReprogramRejectsNewPastHourWithoutChangingContract(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	current := time.Now().UTC().Truncate(time.Hour)
	o.StartsAt, o.EndsAt = current.Add(-time.Hour), current.Add(2*time.Hour)
	o.AllowedHours = []time.Time{current.Add(time.Hour)}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	o.AllowedHours = []time.Time{current.Add(-time.Hour), current.Add(time.Hour)}
	change := ScheduleChange{Order: o, Parts: 1, RequestID: uuid.NewString()}
	if _, err = s.PreviewSchedule(context.Background(), o.ID, change); !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("preview accepted retroactive hour: %v", err)
	}
	if _, err = s.ReprogramOrder(context.Background(), o.ID, change, "test"); !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("save accepted retroactive hour: %v", err)
	}
}

func TestReprogramRejectsCurrentHourWhenPresentationWouldCrossBoundary(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	current := time.Now().UTC().Truncate(time.Hour)
	o.StartsAt, o.EndsAt = current, current.Add(2*time.Hour)
	o.AllowedHours = []time.Time{current.Add(time.Hour)}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return current.Add(59*time.Minute + 35*time.Second) }
	o.AllowedHours = []time.Time{current, current.Add(time.Hour)}
	change := ScheduleChange{Order: o, Parts: 1, RequestID: uuid.NewString()}
	if _, err = s.PreviewSchedule(context.Background(), o.ID, change); !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("preview accepted too-late hour: %v", err)
	}
	if _, err = s.ReprogramOrder(context.Background(), o.ID, change, "test"); !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("save accepted too-late hour: %v", err)
	}
}

func TestReprogramDraftChangesQuotaModeAndDatesTogether(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour).Add(48 * time.Hour)
	o.Mode, o.Goal = "REACH", 4
	o.StartsAt, o.EndsAt = base, base.Add(4*time.Hour)
	o.AllowedHours = []time.Time{base, base.Add(time.Hour), base.Add(2 * time.Hour), base.Add(3 * time.Hour)}
	got, err := s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, RequestID: uuid.NewString()}, "test")
	if err != nil {
		t.Fatal(err)
	}
	if got.Mode != "REACH" || got.Goal != 4 || !got.StartsAt.Equal(base) || len(got.AllowedHours) != 4 {
		t.Fatalf("mode/date edit lost: %+v", got)
	}
}

func TestReprogramDraftWithoutReservationsDoesNotInventParts(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	hour := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = hour, hour.Add(time.Hour)
	o.AllowedHours = []time.Time{hour}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	o.EndsAt = hour.Add(2 * time.Hour)
	o.AllowedHours = []time.Time{hour.Add(time.Hour)}
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, AutoTransfer: true, RequestID: uuid.NewString()}, "test")
	if err != nil {
		t.Fatal(err)
	}
	var count int
	if err = s.db.QueryRow(context.Background(), `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1`, o.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("draft without reservations acquired %d parts", count)
	}
}

func TestExtendSaleKeepsStartedHours(t *testing.T) {
	for _, tc := range []struct {
		name    string
		legacy  bool
		elapsed time.Duration
	}{
		{"during original hour", false, 30 * time.Minute},
		{"last seconds of original hour", false, 59*time.Minute + 45*time.Second},
		{"original hour already ended", false, 70 * time.Minute},
		{"legacy unrestricted calendar after original hour ended", true, 70 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			o := seedOrder(t, s, "SHARE", 0)
			pauseOrderForEdit(t, s, &o)
			base := s.now().UTC().Truncate(time.Hour)
			o.StartsAt, o.EndsAt = base, base.Add(time.Hour)
			if !tc.legacy {
				o.AllowedHours = []time.Time{base}
			}
			var err error
			o, err = s.SaveOrder(ctx, o.ID, o, "test")
			if err != nil {
				t.Fatal(err)
			}
			if err = s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{base}, Slots: 1}, "test"); err != nil {
				t.Fatal(err)
			}
			o.Status = "ACTIVE"
			if _, err = s.db.Exec(ctx, `UPDATE ad_orders SET status='ACTIVE' WHERE id=$1`, o.ID); err != nil {
				t.Fatal(err)
			}
			s.now = func() time.Time { return base.Add(tc.elapsed) }
			o.EndsAt = base.Add(3 * time.Hour)
			o.AllowedHours = []time.Time{base, base.Add(time.Hour), base.Add(2 * time.Hour)}
			change := ScheduleChange{Order: o, Preserve: true, AutoTransfer: true, RequestID: uuid.NewString()}
			preview, err := s.PreviewSchedule(ctx, o.ID, change)
			if err != nil {
				t.Fatalf("preview blocked extension: %v", err)
			}
			if len(preview.Conflicts) > 0 {
				t.Fatalf("false conflict: %+v", preview)
			}
			saved, err := s.ReprogramOrder(ctx, o.ID, change, "test")
			if err != nil {
				t.Fatalf("save blocked extension: %v", err)
			}
			if len(saved.AllowedHours) != 3 || !saved.EndsAt.Equal(base.Add(3*time.Hour)) {
				t.Fatalf("wrong extended schedule: %+v", saved)
			}
		})
	}
}

func TestRetainedClosingHourCannotAcquireAdditionalParts(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	base := s.now().UTC().Truncate(time.Hour)
	o.StartsAt, o.EndsAt, o.AllowedHours = base, base.Add(time.Hour), []time.Time{base}
	var err error
	o, err = s.SaveOrder(ctx, o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{base}, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return base.Add(59*time.Minute + 45*time.Second) }
	o.EndsAt, o.AllowedHours = base.Add(3*time.Hour), []time.Time{base, base.Add(time.Hour), base.Add(2 * time.Hour)}
	change := ScheduleChange{Order: o, Parts: 2, RequestID: uuid.NewString()}
	if _, err = s.PreviewSchedule(ctx, o.ID, change); !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("late increase preview accepted: %v", err)
	}
	if _, err = s.ReprogramOrder(ctx, o.ID, change, "test"); !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("late increase accepted: %v", err)
	}
	var parts int
	if err = s.db.QueryRow(ctx, `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1`, o.ID).Scan(&parts); err != nil {
		t.Fatal(err)
	}
	if parts != 1 {
		t.Fatalf("late increase changed own allocation: %d", parts)
	}
}

func TestExtendActiveSaleCountsOwnSlotsAndRollsBackRealConflict(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		t.Run(fmt.Sprintf("new_hour_blocked=%t", blocked), func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			base := s.now().UTC().Truncate(time.Hour).Add(48 * time.Hour)
			o := seedOrder(t, s, "SHARE", 0)
			pauseOrderForEdit(t, s, &o)
			o.StartsAt, o.EndsAt, o.AllowedHours = base, base.Add(time.Hour), []time.Time{base}
			var err error
			o, err = s.SaveOrder(ctx, o.ID, o, "test")
			if err != nil {
				t.Fatal(err)
			}
			if err = s.Book(ctx, Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 1}, "test"); err != nil {
				t.Fatal(err)
			}
			other := seedOrder(t, s, "SHARE", 0)
			pauseOrderForEdit(t, s, &other)
			other.StartsAt, other.EndsAt = base, base.Add(3*time.Hour)
			other, err = s.SaveOrder(ctx, other.ID, other, "test")
			if err != nil {
				t.Fatal(err)
			}
			if err = s.Book(ctx, Booking{OrderID: other.ID, Hours: []time.Time{base}, Slots: 3}, "test"); err != nil {
				t.Fatal(err)
			}
			if blocked {
				if err = s.Book(ctx, Booking{OrderID: other.ID, Hours: []time.Time{base.Add(2 * time.Hour)}, Slots: 4}, "test"); err != nil {
					t.Fatal(err)
				}
			}
			o.Status = "ACTIVE"
			if _, err = s.db.Exec(ctx, `UPDATE ad_orders SET status='ACTIVE',confirmed=7 WHERE id=$1`, o.ID); err != nil {
				t.Fatal(err)
			}
			o.EndsAt, o.AllowedHours = base.Add(3*time.Hour), []time.Time{base, base.Add(time.Hour), base.Add(2 * time.Hour)}
			change := ScheduleChange{Order: o, Preserve: true, AutoTransfer: true, RequestID: uuid.NewString()}
			preview, err := s.PreviewSchedule(ctx, o.ID, change)
			if err != nil {
				t.Fatal(err)
			}
			if len(preview.Hours) != 3 || preview.Hours[0].OwnedParts != 1 || preview.Hours[0].FreeParts != 0 || preview.Hours[0].AddParts != 0 {
				t.Fatalf("own slot miscounted: %+v", preview)
			}
			if blocked {
				if len(preview.Conflicts) != 1 || !preview.Conflicts[0].Hour.Equal(base.Add(2*time.Hour)) {
					t.Fatalf("wrong conflict: %+v", preview.Conflicts)
				}
				if _, err = s.ReprogramOrder(ctx, o.ID, change, "test"); !errors.Is(err, ErrConflict) {
					t.Fatalf("real conflict not rejected: %v", err)
				}
				orders, err := s.Orders(ctx)
				var current Order
				for _, item := range orders {
					if item.ID == o.ID {
						current = item
					}
				}
				if err != nil || current.Version != o.Version || len(current.AllowedHours) != 1 || current.Confirmed != 7 {
					t.Fatalf("partial contract mutation: %+v %v", current, err)
				}
			} else {
				o.ScheduleAllocation = change.allocation()
				review, err := s.Readiness(ctx, o)
				if err != nil || !review.CanActivate {
					t.Fatalf("review blocked own slots: %+v %v", review, err)
				}
				o.ReviewSignature, o.AcknowledgedRisks, o.requireReview = review.ReviewSignature, review.RiskCodes, true
				change.Order = o
				first, err := s.ReprogramOrder(ctx, o.ID, change, "test")
				if err != nil || first.Confirmed != 7 || len(first.AllowedHours) != 3 {
					t.Fatalf("extend failed: %+v %v", first, err)
				}
				second, err := s.ReprogramOrder(ctx, o.ID, change, "test")
				if err != nil || second.Version != first.Version {
					t.Fatalf("replay changed contract: %+v %v", second, err)
				}
			}
			var own, competing int
			if err = s.db.QueryRow(ctx, `SELECT count(*) FILTER(WHERE order_id=$2),count(*) FILTER(WHERE order_id=$3) FROM ad_inventory_slots WHERE hour=$1`, base, o.ID, other.ID).Scan(&own, &competing); err != nil {
				t.Fatal(err)
			}
			if own != 1 || competing != 3 {
				t.Fatalf("original hour changed own=%d other=%d", own, competing)
			}
		})
	}
}
