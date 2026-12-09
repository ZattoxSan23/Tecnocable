package delivery

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "ads_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = pool.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		defer pool.Close()
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("cleanup schema %s: %v", schema, err)
		}
	})
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	_, err = db.Exec(ctx, `CREATE TABLE profiles(id uuid primary key);CREATE TABLE ad_campaigns(id uuid primary key, published bool default true, archived_at timestamptz, placements text[] default '{PLAYBACK}',display_seconds int default 10); CREATE TABLE ad_campaign_targets(campaign_id uuid,target_type text,target_id uuid,section text);`)
	if err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../../migrations/000035_ad_delivery.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	migration, err = os.ReadFile("../../../migrations/000045_ad_delivery_capacity_and_idempotency.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	migration, err = os.ReadFile("../../../migrations/000046_ad_business_settings.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	migration, err = os.ReadFile("../../../migrations/000047_ad_order_schedule_and_withdrawal.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	migration, err = os.ReadFile("../../../migrations/000048_ad_visible_heartbeat.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	migration, err = os.ReadFile("../../../migrations/000050_ad_delivery_review_and_diagnostics.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	migration, err = os.ReadFile("../../../migrations/000051_ad_playback_interval_minutes.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	return NewStore(db)
}
func seedOrder(t *testing.T, s *Store, mode string, goal int64) Order {
	t.Helper()
	id := uuid.NewString()
	_, err := s.db.Exec(context.Background(), `INSERT INTO ad_campaigns(id) VALUES($1)`, id)
	if err != nil {
		t.Fatal(err)
	}
	o := Order{CampaignID: id, Name: "Prueba", Advertiser: "Empresa", Mode: mode, Goal: goal, Status: "ACTIVE", StartsAt: time.Now().UTC().Truncate(time.Hour), EndsAt: time.Now().UTC().Truncate(time.Hour).Add(24 * time.Hour), Pace: "ASAP", Currency: "PEN"}
	// Tests below exercise allocation directly; activation prerequisites have their own regression.
	if mode == "SHARE" {
		o.Status = "DRAFT"
	}
	o, err = s.SaveOrder(context.Background(), "", o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if mode == "SHARE" {
		o.Status = "ACTIVE"
		if _, err = s.db.Exec(context.Background(), `UPDATE ad_orders SET status='ACTIVE' WHERE id=$1`, o.ID); err != nil {
			t.Fatal(err)
		}
	}
	return o
}
func TestConcurrentBookingsCannotOversell(t *testing.T) {
	s := testStore(t)
	a := seedOrder(t, s, "SHARE", 0)
	b := seedOrder(t, s, "SHARE", 0)
	ctx := context.Background()
	start := a.StartsAt
	if err := s.Book(ctx, Booking{OrderID: a.ID, From: start, To: start.Add(time.Hour), Slots: 3}, "test"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []string{a.ID, b.ID} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			results <- s.Book(ctx, Booking{OrderID: id, From: start, To: start.Add(time.Hour), Slots: 1}, "test")
		}(id)
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("got %d successful bookings", success)
	}
}
func TestConcurrentFinalQuotaIsReservedOnce(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 400)
	ctx := context.Background()
	if _, err := s.db.Exec(ctx, `UPDATE ad_orders SET confirmed=399 WHERE id=$1`, o.ID); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan bool, 100)
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tx, err := s.db.Begin(ctx)
			if err != nil {
				results <- false
				return
			}
			defer tx.Rollback(ctx)
			ok, err := reserveQuota(ctx, tx, o.ID, 400)
			if err == nil {
				err = tx.Commit(ctx)
			}
			results <- ok && err == nil
		}()
	}
	wg.Wait()
	close(results)
	success := 0
	for ok := range results {
		if ok {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("reserved last quota %d times", success)
	}
}

func TestReleaseBookingHonorsRequestedParticipationCount(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	ctx := context.Background()
	b := Booking{OrderID: o.ID, From: o.StartsAt, To: o.StartsAt.Add(time.Hour), Slots: 3}
	if err := s.Book(ctx, b, "admin"); err != nil {
		t.Fatal(err)
	}
	b.Slots = 1
	if err := s.ReleaseBooking(ctx, b, "admin"); err != nil {
		t.Fatal(err)
	}
	slots, err := s.Inventory(ctx, b.From, b.To)
	if err != nil {
		t.Fatal(err)
	}
	remaining := 0
	for _, slot := range slots {
		if slot.OrderID != nil {
			remaining++
		}
	}
	if remaining != 2 {
		t.Fatalf("retained %d wanted2", remaining)
	}
}
func TestSaveOrderDoesNotEchoForgedMetrics(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 400)
	o.Confirmed = 999
	o.Reserved = 999
	o.Reach = 999
	actual, err := s.SaveOrder(context.Background(), o.ID, o, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if actual.Confirmed != 0 || actual.Reserved != 0 || actual.Reach != 0 {
		t.Fatalf("forged metrics echoed %+v", actual)
	}
}

func TestDraftSaleCanChangeModeBeforeDeliveryOrBooking(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	if _, err := s.db.Exec(ctx, `UPDATE ad_orders SET status='DRAFT' WHERE id=$1`, o.ID); err != nil {
		t.Fatal(err)
	}
	o.Status = "DRAFT"
	o.Mode = "IMPRESSIONS"
	o.Goal = 100
	saved, err := s.SaveOrder(ctx, o.ID, o, "admin")
	if err != nil || saved.Mode != "IMPRESSIONS" || saved.Goal != 100 {
		t.Fatalf("expected editable unsold draft, got %+v, %v", saved, err)
	}
	o = saved
	o.Mode = "REACH"
	o.Goal = 40
	saved, err = s.SaveOrder(ctx, o.ID, o, "admin")
	if err != nil || saved.Mode != "REACH" || saved.Goal != 40 {
		t.Fatalf("expected editable unsold draft, got %+v, %v", saved, err)
	}
}

func TestSaleModeCannotChangeAfterBooking(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	if err := s.Book(ctx, Booking{OrderID: o.ID, From: o.StartsAt, To: o.StartsAt.Add(time.Hour), Slots: 1}, "admin"); err != nil {
		t.Fatal(err)
	}
	o.Mode = "REACH"
	o.Goal = 100
	if _, err := s.SaveOrder(ctx, o.ID, o, "admin"); !errors.Is(err, ErrModeLocked) {
		t.Fatalf("changed booked sale mode: %v", err)
	}
}

func TestMovingBookedSaleExplainsReservationConflict(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	if err := s.Book(ctx, Booking{OrderID: o.ID, From: o.StartsAt, To: o.StartsAt.Add(time.Hour), Slots: 1}, "admin"); err != nil {
		t.Fatal(err)
	}
	o.StartsAt = o.StartsAt.Add(2 * time.Hour)
	o.EndsAt = o.EndsAt.Add(2 * time.Hour)
	if _, err := s.SaveOrder(ctx, o.ID, o, "admin"); !errors.Is(err, ErrBookingScheduleLocked) {
		t.Fatalf("expected actionable booking conflict, got %v", err)
	}
}

func TestPastBookingRemainsInHistoryWhenSaleDatesMove(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	pastHour := o.StartsAt.Add(-3 * time.Hour)
	if _, err := s.db.Exec(ctx, `UPDATE ad_orders SET starts_at=$2 WHERE id=$1`, o.ID, pastHour); err != nil {
		t.Fatal(err)
	}
	if err := s.Book(ctx, Booking{OrderID: o.ID, From: pastHour, To: pastHour.Add(time.Hour), Slots: 1}, "admin"); err != nil {
		t.Fatal(err)
	}
	o.Status = "PAUSED"
	o.StartsAt = o.StartsAt.Add(2 * time.Hour)
	o.EndsAt = o.EndsAt.Add(2 * time.Hour)
	if _, err := s.SaveOrder(ctx, o.ID, o, "admin"); err != nil {
		t.Fatalf("past reservation should remain historical while moving future dates: %v", err)
	}
	var retained int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1 AND hour=$2`, o.ID, pastHour).Scan(&retained); err != nil || retained != 1 {
		t.Fatalf("past assignment was lost: count=%d err=%v", retained, err)
	}
}

func TestReducingGoalToConfirmedCompletesOrder(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	if _, err := s.db.Exec(context.Background(), `UPDATE ad_orders SET confirmed=5 WHERE id=$1`, o.ID); err != nil {
		t.Fatal(err)
	}
	o.Goal = 5
	saved, err := s.SaveOrder(context.Background(), o.ID, o, "admin")
	if err != nil || saved.Status != "COMPLETED" {
		t.Fatalf("expected completion %+v %v", saved, err)
	}
}

func TestPolicyRejectsStaleVersion(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	p, err := s.Policy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p.EntryGraceSeconds = 90
	updated, err := s.SetPolicy(ctx, p, "admin")
	if err != nil {
		t.Fatal(err)
	}
	p.EntryGraceSeconds = 120
	if _, err := s.SetPolicy(ctx, p, "admin"); err == nil {
		t.Fatal("stale policy update accepted")
	}
	current, err := s.Policy(ctx)
	if err != nil || current.Version != updated.Version || current.EntryGraceSeconds != 90 {
		t.Fatalf("policy changed after stale write: %+v %v", current, err)
	}
}
func TestPolicyStoresShorterPlaybackInterval(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	policy, err := s.Policy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	policy.IntervalSeconds = 600
	saved, err := s.SetPolicy(ctx, policy, "test")
	if err != nil || saved.IntervalSeconds != 600 {
		t.Fatalf("short interval not saved: %+v %v", saved, err)
	}
	read, err := s.Policy(ctx)
	if err != nil || read.IntervalSeconds != 600 {
		t.Fatalf("short interval not read: %+v %v", read, err)
	}
}

func TestBookingRetryIsIdempotent(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	ctx := context.Background()
	b := Booking{OrderID: o.ID, From: o.StartsAt, To: o.StartsAt.Add(time.Hour), Slots: 1, RequestID: uuid.NewString()}
	if err := s.Book(ctx, b, "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.Book(ctx, b, "admin"); err != nil {
		t.Fatalf("same retry failed: %v", err)
	}
	var occupied int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM ad_inventory_slots WHERE hour=$1 AND order_id=$2`, b.From, o.ID).Scan(&occupied); err != nil {
		t.Fatal(err)
	}
	if occupied != 1 {
		t.Fatalf("retry occupied %d slots", occupied)
	}
	b.Slots = 2
	if err := s.Book(ctx, b, "admin"); err == nil {
		t.Fatal("request ID reused with different body")
	}
}
func TestBookingRetryCanonicalizesEquivalentHours(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	key := uuid.NewString()
	b := Booking{RequestID: key, OrderID: o.ID, From: o.StartsAt, To: o.StartsAt.Add(time.Hour), Slots: 1}
	if err := s.Book(ctx, b, "admin"); err != nil {
		t.Fatal(err)
	}
	lima, _ := time.LoadLocation("America/Lima")
	same := Booking{RequestID: strings.ToUpper(key), OrderID: strings.ToUpper(o.ID), Hours: []time.Time{o.StartsAt.In(lima)}, Slots: 1}
	if err := s.Book(ctx, same, "admin"); err != nil {
		t.Fatalf("semantic retry failed: %v", err)
	}
	var count int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM ad_inventory_slots WHERE hour=$1 AND order_id=$2`, o.StartsAt, o.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("retry booked %d parts", count)
	}
}

func TestCapacitySnapshotAndInventory(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	first := o.StartsAt
	if err := s.Book(ctx, Booking{OrderID: o.ID, From: first, To: first.Add(time.Hour), Slots: 4}, "admin"); err != nil {
		t.Fatal(err)
	}
	p, err := s.Policy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p.DefaultParts = 6
	if _, err = s.SetPolicy(ctx, p, "admin"); err != nil {
		t.Fatal(err)
	}
	second := first.Add(time.Hour)
	if err := s.Book(ctx, Booking{OrderID: o.ID, From: second, To: second.Add(time.Hour), Slots: 6}, "admin"); err != nil {
		t.Fatal(err)
	}
	items, err := s.Inventory(ctx, first, second.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	counts := map[time.Time]int{}
	for _, item := range items {
		counts[item.Hour.UTC()]++
		if item.CapacityParts != 4 && item.CapacityParts != 6 {
			t.Fatalf("invalid capacity %+v", item)
		}
	}
	if counts[first.UTC()] != 4 || counts[second.UTC()] != 6 {
		t.Fatalf("capacity changed historical hour: %+v", counts)
	}
}

func TestNoncontiguousBookingIsAtomic(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	a := seedOrder(t, s, "SHARE", 0)
	b := seedOrder(t, s, "SHARE", 0)
	first := a.StartsAt
	second := first.Add(2 * time.Hour)
	if err := s.Book(ctx, Booking{OrderID: a.ID, Hours: []time.Time{second}, Slots: 4}, "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.Book(ctx, Booking{OrderID: b.ID, Hours: []time.Time{first, second}, Slots: 1}, "admin"); err == nil {
		t.Fatal("accepted partially conflicting range")
	}
	var occupied int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM ad_inventory_slots WHERE hour=$1 AND order_id=$2`, first, b.ID).Scan(&occupied); err != nil {
		t.Fatal(err)
	}
	if occupied != 0 {
		t.Fatalf("partial booking persisted %d slots", occupied)
	}
}
func TestBookingConflictListsEveryHourAndAvailability(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	a := seedOrder(t, s, "SHARE", 0)
	b := seedOrder(t, s, "SHARE", 0)
	h := a.StartsAt
	for _, hour := range []time.Time{h, h.Add(2 * time.Hour)} {
		if err := s.Book(ctx, Booking{OrderID: a.ID, Hours: []time.Time{hour}, Slots: 3}, "admin"); err != nil {
			t.Fatal(err)
		}
	}
	err := s.Book(ctx, Booking{OrderID: b.ID, Hours: []time.Time{h, h.Add(time.Hour), h.Add(2 * time.Hour)}, Slots: 2}, "admin")
	var conflict *BookingConflictError
	if !errors.As(err, &conflict) || len(conflict.Hours) != 2 {
		t.Fatalf("missing all conflicts: %T %v", err, err)
	}
	for _, hour := range conflict.Hours {
		if hour.CapacityParts != 4 || hour.FreeParts != 1 || hour.OwnedParts != 0 || hour.RequestedParts != 2 {
			t.Fatalf("bad availability %+v", hour)
		}
	}
	var occupied int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM ad_inventory_slots WHERE hour=$1 AND order_id=$2`, h.Add(time.Hour), b.ID).Scan(&occupied); err != nil {
		t.Fatal(err)
	}
	if occupied != 0 {
		t.Fatal("partial booking persisted")
	}
}
func TestExclusiveBookingUsesEachHoursCapacityAtomically(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	first := o.StartsAt.Add(time.Hour)
	second := first.Add(time.Hour)
	s.now = func() time.Time { return first.Add(-time.Hour) }
	if _, err := s.SetHourCapacity(ctx, second, 6, 0, "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{first, second}, Exclusive: true, Slots: 0, RequestID: uuid.NewString()}, "admin"); err != nil {
		t.Fatal(err)
	}
	items, err := s.Inventory(ctx, first, second.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	counts := map[time.Time]int{}
	for _, item := range items {
		if item.OrderID != nil && *item.OrderID == o.ID {
			counts[item.Hour.UTC()]++
		}
	}
	if counts[first.UTC()] != 4 || counts[second.UTC()] != 6 {
		t.Fatalf("not exclusive at both capacities %+v", counts)
	}
}
func TestExclusiveBookingConflictRollsBackOtherHours(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	other := seedOrder(t, s, "SHARE", 0)
	first := o.StartsAt.Add(time.Hour)
	second := first.Add(time.Hour)
	s.now = func() time.Time { return first.Add(-time.Hour) }
	if _, err := s.SetHourCapacity(ctx, second, 6, 0, "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.Book(ctx, Booking{OrderID: other.ID, Hours: []time.Time{second}, Slots: 1}, "admin"); err != nil {
		t.Fatal(err)
	}
	err := s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{first, second}, Exclusive: true, Slots: 0}, "admin")
	var conflict *BookingConflictError
	if !errors.As(err, &conflict) || len(conflict.Hours) != 1 || conflict.Hours[0].CapacityParts != 6 || conflict.Hours[0].RequestedParts != 6 {
		t.Fatalf("wrong exclusive conflict %v", err)
	}
	var occupied int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM ad_inventory_slots WHERE hour=$1 AND order_id=$2`, first, o.ID).Scan(&occupied); err != nil {
		t.Fatal(err)
	}
	if occupied != 0 {
		t.Fatal("partial exclusive booking persisted")
	}
}

func TestOrderSchedulePersistsAndRejectsStaleEdit(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	o.AllowedHours = []time.Time{o.StartsAt.Add(time.Hour), o.StartsAt.Add(3 * time.Hour)}
	updated, err := s.SaveOrder(ctx, o.ID, o, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.AllowedHours) != 2 {
		t.Fatalf("schedule absent: %+v", updated)
	}
	o.Name = "stale"
	if _, err = s.SaveOrder(ctx, o.ID, o, "admin"); err == nil {
		t.Fatal("stale order update accepted")
	}
}
func TestOrderCreateRetryUsesRequestID(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	campaign := uuid.NewString()
	if _, err := s.db.Exec(ctx, `INSERT INTO ad_campaigns(id) VALUES($1)`, campaign); err != nil {
		t.Fatal(err)
	}
	start := time.Now().UTC().Truncate(time.Hour)
	o := Order{RequestID: uuid.NewString(), CampaignID: campaign, Name: "Venta", Advertiser: "Empresa", Mode: "IMPRESSIONS", Goal: 10, Status: "DRAFT", StartsAt: start, EndsAt: start.Add(24 * time.Hour), Pace: "ASAP", Currency: "PEN"}
	a, err := s.SaveOrder(ctx, "", o, "admin")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.SaveOrder(ctx, "", o, "admin")
	if err != nil || b.ID != a.ID {
		t.Fatalf("retry created another order %+v %v", b, err)
	}
	o.Name = "Otra"
	if _, err := s.SaveOrder(ctx, "", o, "admin"); err == nil {
		t.Fatal("request ID accepted changed body")
	}
}
func TestOrderCreateRetryIgnoresResponseFieldsAndTimeAlias(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	campaign := uuid.NewString()
	if _, err := s.db.Exec(ctx, `INSERT INTO ad_campaigns(id) VALUES($1)`, campaign); err != nil {
		t.Fatal(err)
	}
	start := time.Now().UTC().Truncate(time.Hour)
	key := uuid.NewString()
	o := Order{RequestID: key, CampaignID: campaign, Name: "Venta", Advertiser: "Empresa", Mode: "IMPRESSIONS", Goal: 10, Status: "DRAFT", StartsAt: start, EndsAt: start.Add(24 * time.Hour), Pace: "ASAP", Currency: "PEN"}
	first, err := s.SaveOrder(ctx, "", o, "admin")
	if err != nil {
		t.Fatal(err)
	}
	lima, _ := time.LoadLocation("America/Lima")
	o.RequestID = strings.ToUpper(key)
	o.CampaignID = strings.ToUpper(campaign)
	o.StartsAt = o.StartsAt.In(lima)
	o.EndsAt = o.EndsAt.In(lima)
	o.Version = 99
	o.Confirmed = 99
	retry, err := s.SaveOrder(ctx, "", o, "admin")
	if err != nil || retry.ID != first.ID {
		t.Fatalf("semantic order retry %+v %v", retry, err)
	}
}
func TestHourCapacityRejectsCommittedHour(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	hour := o.StartsAt.Add(time.Hour)
	s.now = func() time.Time { return o.StartsAt.Add(-time.Hour) }
	changed, err := s.SetHourCapacity(ctx, hour, 6, 0, "admin")
	if err != nil || changed.CapacityParts != 6 {
		t.Fatalf("set six parts %+v %v", changed, err)
	}
	if err := s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{hour}, Slots: 6}, "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SetHourCapacity(ctx, hour, 4, changed.Version, "admin"); err == nil {
		t.Fatal("changed sold hour")
	}
}
func TestVirtualHourCapacityVersionAndStaleSnapshot(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	hour := time.Now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	items, err := s.Inventory(ctx, hour, hour.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 || items[0].Version != 0 {
		t.Fatalf("virtual version %+v", items)
	}
	saved, err := s.SetHourCapacity(ctx, hour, 6, 0, "admin")
	if err != nil {
		t.Fatal(err)
	}
	current, err := s.SetHourCapacity(ctx, hour, 8, 0, "admin")
	if !errors.Is(err, ErrVersionConflict) || current.Version != saved.Version || current.CapacityParts != 6 {
		t.Fatalf("stale current %+v %v", current, err)
	}
}
