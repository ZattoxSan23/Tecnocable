package delivery

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"os"
	"strings"
	"testing"
	"time"
)

func prepareEngine(t *testing.T, s *Store) (string, string) {
	t.Helper()
	ctx := context.Background()
	_, err := s.db.Exec(ctx, `ALTER TABLE profiles ADD customer_ref text DEFAULT 'customer',ADD enabled bool DEFAULT true,ADD maturity_level int DEFAULT 18;
 CREATE TABLE assets(id uuid primary key,object_key text);
 CREATE TABLE seasons(id uuid primary key,series_id uuid);CREATE TABLE episodes(id uuid primary key,season_id uuid);
 ALTER TABLE ad_campaigns ADD name text DEFAULT 'Banner',ADD asset_id uuid,ADD alt_text text DEFAULT '',ADD priority int DEFAULT 0,ADD maturity_level int DEFAULT 0,ADD height_fraction double precision DEFAULT .125,ADD starts_at timestamptz,ADD ends_at timestamptz,ADD timezone text DEFAULT 'America/Lima',ADD active_days smallint[] DEFAULT '{}',ADD daily_start_minute int DEFAULT 0,ADD daily_end_minute int DEFAULT 1440,ADD repeat_after_seconds int DEFAULT 3600,ADD created_at timestamptz DEFAULT now();
 CREATE TABLE IF NOT EXISTS ad_campaign_targets(campaign_id uuid,target_type text,target_id uuid,section text);
 INSERT INTO assets SELECT id,'banner.png' FROM ad_campaigns;
 UPDATE ad_campaigns SET asset_id=id;
 INSERT INTO ad_campaign_targets(campaign_id,target_type) SELECT id,'GLOBAL' FROM ad_campaigns;`)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../../../migrations/000034_audience.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(ctx, strings.Split(string(b), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	profile, playback := uuid.NewString(), uuid.NewString()
	if _, err = s.db.Exec(ctx, `INSERT INTO profiles(id) VALUES($1)`, profile); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(ctx, `INSERT INTO audience_profile_clock(profile_id,customer_ref,watched_seconds) VALUES($1,'customer',3599)`, profile); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(ctx, `INSERT INTO audience_sessions(session_id,customer_ref,profile_id,content_type,content_id,state,foreground,watched_seconds,continuous_playing_seconds,updated_at,lease_expires_at) VALUES($1,'customer',$2,'MOVIE',$3,'PLAYING',true,3599,3599,$4,$4::timestamptz+interval '90 seconds')`, playback, profile, uuid.NewString(), s.now()); err != nil {
		t.Fatal(err)
	}
	return profile, playback
}
func TestEngineWaitsThenCompletesQuotaIdempotently(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "REACH", 1)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	v, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || v != nil {
		t.Fatalf("ad before hour: %+v %v", v, err)
	}
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id=$1`, profile)
	v, err = s.Select(ctx, "customer", profile, playback)
	if err != nil || v == nil {
		t.Fatalf("no ad at hour: %+v %v", v, err)
	}
	same, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || same == nil || same.ID != v.ID {
		t.Fatal("selection not idempotent", err)
	}
	v, err = s.Authorize(ctx, "customer", profile, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Second)
	if err = s.Confirm(ctx, "another-customer", profile, v.ID, 2000, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign confirmation: %v", err)
	}
	if err = s.Finish(ctx, "customer", uuid.NewString(), v.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign profile finish: %v", err)
	}
	if err = s.Confirm(ctx, "customer", profile, v.ID, 2000, now); err != nil {
		t.Fatal(err)
	}
	if err = s.Confirm(ctx, "customer", profile, v.ID, 2000, now); err != nil {
		t.Fatal(err)
	}
	orders, err := s.Orders(ctx)
	if err != nil || len(orders) != 1 || orders[0].Confirmed != 1 || orders[0].Reserved != 0 || orders[0].Status != "COMPLETED" {
		t.Fatalf("bad quota %+v %v", orders, err)
	}
	if err = s.Finish(ctx, "customer", profile, v.ID); err != nil {
		t.Fatal(err)
	}
	v, err = s.Select(ctx, "customer", profile, playback)
	if err != nil || v != nil {
		t.Fatalf("immediate repeated ad %+v %v", v, err)
	}
}

func TestCycleAdoptsReducedIntervalWithoutLosingCredit(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=1799 WHERE profile_id=$1`, profile)
	if v, err := s.Select(ctx, "customer", profile, playback); err != nil || v != nil {
		t.Fatalf("early %+v %v", v, err)
	}
	p, _ := s.Policy(ctx)
	p.IntervalSeconds = 1800
	if _, err := s.SetPolicy(ctx, p, "test"); err != nil {
		t.Fatal(err)
	}
	if v, err := s.Select(ctx, "customer", profile, playback); err != nil || v != nil {
		t.Fatalf("1799 %+v %v", v, err)
	}
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=1800 WHERE profile_id=$1`, profile)
	v, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || v == nil {
		t.Fatalf("1800 %+v %v", v, err)
	}
	p, _ = s.Policy(ctx)
	p.IntervalSeconds = 300
	s.SetPolicy(ctx, p, "test")
	same, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || same == nil || same.ID != v.ID {
		t.Fatalf("pending ad changed %+v %v", same, err)
	}
	var baseline float64
	var interval int
	s.db.QueryRow(ctx, `SELECT baseline,interval_seconds FROM ad_profile_cycles WHERE profile_id=$1`, profile).Scan(&baseline, &interval)
	if baseline != 0 || interval != 1800 {
		t.Fatalf("cycle altered baseline=%v interval=%v", baseline, interval)
	}
}

func TestCycleIncreaseKeepsStartedInterval(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	p, _ := s.Policy(ctx)
	p.IntervalSeconds = 1800
	if _, err := s.SetPolicy(ctx, p, "test"); err != nil {
		t.Fatal(err)
	}
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=1799 WHERE profile_id=$1`, profile)
	if v, err := s.Select(ctx, "customer", profile, playback); err != nil || v != nil {
		t.Fatalf("early %+v %v", v, err)
	}
	p, _ = s.Policy(ctx)
	p.IntervalSeconds = 3600
	s.SetPolicy(ctx, p, "test")
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=1800 WHERE profile_id=$1`, profile)
	if v, err := s.Select(ctx, "customer", profile, playback); err != nil || v == nil {
		t.Fatalf("cycle increase changed prior agreement %+v %v", v, err)
	}
}
func TestReservedExclusiveSlotNeverGoesToVolumeOrder(t *testing.T) {
	s := testStore(t)
	exclusive := seedOrder(t, s, "SHARE", 0)
	seedOrder(t, s, "IMPRESSIONS", 400)
	now := exclusive.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	if err := s.Book(ctx, Booking{OrderID: exclusive.ID, From: exclusive.StartsAt, To: exclusive.EndsAt, Slots: 4}, "admin"); err != nil {
		t.Fatal(err)
	}
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id=$1`, profile)
	v, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || v == nil || v.OrderID != exclusive.ID {
		t.Fatalf("exclusive violated %+v %v", v, err)
	}
}
func TestFailedLoadingReleasesReservationWithoutLosingWatchTime(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 1)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id=$1`, profile)
	v, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || v == nil {
		t.Fatal(err)
	}
	if err = s.Finish(ctx, "customer", profile, v.ID); err != nil {
		t.Fatal(err)
	}
	next, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || next == nil || next.ID == v.ID {
		t.Fatalf("lost opportunity %+v %v", next, err)
	}
}

func TestConfirmationCannotClaimMoreThanBannerDuration(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 1)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id=$1`, profile)
	v, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || v == nil {
		t.Fatal(err)
	}
	v, err = s.Authorize(ctx, "customer", profile, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Second)
	if s.Confirm(ctx, "customer", profile, v.ID, 30000, now) == nil {
		t.Fatal("accepted impossible visible duration")
	}
}
func TestCycleBoundaryExcludesUnreportedPreFinishSeconds(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 2)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600,last_credit_at=$2 WHERE profile_id=$1`, profile, now)
	v, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || v == nil {
		t.Fatal(err)
	}
	v, err = s.Authorize(ctx, "customer", profile, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(10 * time.Second)
	if err = s.Confirm(ctx, "customer", profile, v.ID, 2000, now); err != nil {
		t.Fatal(err)
	}
	if err = s.Finish(ctx, "customer", profile, v.ID); err != nil {
		t.Fatal(err)
	}
	var baseline float64
	if err = s.db.QueryRow(ctx, `SELECT baseline FROM ad_profile_cycles WHERE profile_id=$1`, profile).Scan(&baseline); err != nil {
		t.Fatal(err)
	}
	if baseline < 3610 {
		t.Fatalf("pre-finish heartbeat could credit %f seconds", 3610-baseline)
	}
}

func TestAuthorizationRechecksCampaignAfterWaitingForLock(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 1)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id=$1`, profile)
	v, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || v == nil {
		t.Fatal(err)
	}
	hold, err := s.begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Rollback(ctx)
	result := make(chan error, 1)
	go func() { _, e := s.Authorize(ctx, "customer", profile, v.ID); result <- e }()
	waiting := false
	for i := 0; i < 100; i++ {
		s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event='advisory' AND query LIKE '%620326%')`).Scan(&waiting)
		if waiting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !waiting {
		t.Fatal("authorization did not reach lock")
	}
	if _, err = s.db.Exec(ctx, `UPDATE ad_campaigns SET published=false WHERE id=$1`, o.CampaignID); err != nil {
		t.Fatal(err)
	}
	if err = hold.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-result; !errors.Is(err, ErrConflict) {
		t.Fatalf("authorized unpublished campaign: %v", err)
	}
}

func TestAuthorizationCannotRunPastContractHour(t *testing.T) {
	s := testStore(t)
	order := seedOrder(t, s, "IMPRESSIONS", 1)
	now := order.StartsAt.Add(time.Hour - 10*time.Second)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	if _, err := s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id=$1`, profile); err != nil {
		t.Fatal(err)
	}
	offer, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || offer != nil {
		t.Fatalf("reserved an opportunity without time to authorize: %v %v", offer, err)
	}
	var reserved int64
	if err := s.db.QueryRow(ctx, `SELECT reserved FROM ad_orders WHERE id=$1`, order.ID).Scan(&reserved); err != nil || reserved != 0 {
		t.Fatalf("quota reserved without deliverable window: %d %v", reserved, err)
	}
}
func TestCachedSelectionRejectsExcludedHour(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 2)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	if _, err := s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id=$1`, profile); err != nil {
		t.Fatal(err)
	}
	offer, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || offer == nil {
		t.Fatalf("select %+v %v", offer, err)
	}
	if _, err = s.db.Exec(ctx, `UPDATE ad_orders SET allowed_hours=$2 WHERE id=$1`, o.ID, []time.Time{o.StartsAt.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	retry, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || retry != nil {
		t.Fatalf("cached offer escaped schedule %+v %v", retry, err)
	}
}
func TestAuthorizedRetryRejectsExcludedHourButEvidenceCanConfirm(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 2)
	now := o.StartsAt.Add(5 * time.Minute)
	s.now = func() time.Time { return now }
	profile, playback := prepareEngine(t, s)
	ctx := context.Background()
	if _, err := s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id=$1`, profile); err != nil {
		t.Fatal(err)
	}
	offer, err := s.Select(ctx, "customer", profile, playback)
	if err != nil || offer == nil {
		t.Fatalf("select %+v %v", offer, err)
	}
	if _, err = s.Authorize(ctx, "customer", profile, offer.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(ctx, `UPDATE ad_orders SET allowed_hours=$2 WHERE id=$1`, o.ID, []time.Time{o.StartsAt.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Authorize(ctx, "customer", profile, offer.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("retry escaped schedule %v", err)
	}
	now = now.Add(2 * time.Second)
	if err = s.Confirm(ctx, "customer", profile, offer.ID, 2000, now); err != nil {
		t.Fatalf("started evidence lost: %v", err)
	}
}

func TestSweepFinishesHistoricalConfirmationWithoutAudienceClock(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	prepareEngine(t, s)
	ctx := context.Background()
	id := uuid.NewString()
	_, err := s.db.Exec(ctx, `INSERT INTO ad_delivery_opportunities
	 (id,cycle_id,profile_id,customer_ref,playback_id,order_id,campaign_id,state,
	  created_at,expires_at,authorized_at,confirmed_at,display_seconds,asset_url,alt_text,height_fraction)
	 VALUES($1,$2,$3,'historical',$4,$5,$6,'CONFIRMED',
	  now()-interval '2 hours',now()-interval '2 hours',
	  now()-interval '2 hours',now()-interval '2 hours',10,'https://example.invalid/banner.png','Historical',0.125)`,
		id, uuid.NewString(), uuid.NewString(), uuid.NewString(), o.ID, o.CampaignID)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	var finished *time.Time
	if err = s.db.QueryRow(ctx, `SELECT finished_at FROM ad_delivery_opportunities WHERE id=$1`, id).Scan(&finished); err != nil || finished == nil {
		t.Fatalf("historical confirmation remained open: %v %v", finished, err)
	}
}
