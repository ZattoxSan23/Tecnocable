//go:build integration

package delivery

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCommercialModesDeliverActualGoals(t *testing.T) {
	for _, tc := range []struct {
		name, mode                 string
		goal                       int64
		viewers, rounds, companies int
	}{
		{"four companies share 400 opportunities", "SHARE", 0, 400, 1, 4},
		{"1000 impressions from 500 repeating profiles", "IMPRESSIONS", 1000, 500, 2, 1},
		{"400 unique profiles with 500 candidates", "REACH", 400, 500, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testStore(t)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			orders := make([]Order, tc.companies)
			for i := range orders {
				orders[i] = seedOrder(t, s, tc.mode, tc.goal)
				if tc.mode == "SHARE" {
					if err := s.Book(ctx, Booking{OrderID: orders[i].ID, Hours: []time.Time{orders[i].StartsAt}, Slots: 1}, "test"); err != nil {
						t.Fatal(err)
					}
				}
			}
			at := orders[0].StartsAt.Add(5 * time.Minute)
			var clock atomic.Int64
			clock.Store(at.UnixNano())
			s.now = func() time.Time { return time.Unix(0, clock.Load()).UTC() }
			prepareEngine(t, s)
			if _, err := s.db.Exec(ctx, `INSERT INTO profiles(id) SELECT md5('goal-profile-'||g)::uuid FROM generate_series(1,$1) g`, tc.viewers); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(ctx, `INSERT INTO audience_profile_clock(profile_id,customer_ref,watched_seconds,last_credit_at) SELECT md5('goal-profile-'||g)::uuid,'customer',3700,$2 FROM generate_series(1,$1) g`, tc.viewers, at); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(ctx, `INSERT INTO audience_sessions(session_id,profile_id,customer_ref,content_type,content_id,state,foreground,continuous_playing_seconds,updated_at,lease_expires_at) SELECT md5('goal-session-'||g)::uuid,md5('goal-profile-'||g)::uuid,'customer','MOVIE',md5('goal-movie')::uuid,'PLAYING',true,3700,$2,$2::timestamptz+interval '90 seconds' FROM generate_series(1,$1) g`, tc.viewers, at); err != nil {
				t.Fatal(err)
			}
			type viewer struct{ profile, playback string }
			rows, err := s.db.Query(ctx, `SELECT profile_id::text,session_id::text FROM audience_sessions WHERE session_id IN (SELECT md5('goal-session-'||g)::uuid FROM generate_series(1,$1) g)`, tc.viewers)
			if err != nil {
				t.Fatal(err)
			}
			clients := []viewer{}
			for rows.Next() {
				var v viewer
				if err = rows.Scan(&v.profile, &v.playback); err != nil {
					t.Fatal(err)
				}
				clients = append(clients, v)
			}
			if err = rows.Err(); err != nil {
				t.Fatal(err)
			}
			rows.Close()
			for round := 0; round < tc.rounds; round++ {
				start := at.Add(time.Duration(round) * 2 * time.Hour)
				clock.Store(start.UnixNano())
				if _, err = s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=$1,last_credit_at=$2`, (round+1)*3700, start); err != nil {
					t.Fatal(err)
				}
				if _, err = s.db.Exec(ctx, `UPDATE audience_sessions SET updated_at=$1,lease_expires_at=$1::timestamptz+interval '90 seconds'`, start); err != nil {
					t.Fatal(err)
				}
				jobs := make(chan viewer, len(clients))
				offers := make(chan Opportunity, len(clients))
				failures := make(chan error, len(clients)*3)
				for _, client := range clients {
					jobs <- client
				}
				close(jobs)
				var workers sync.WaitGroup
				for worker := 0; worker < 24; worker++ {
					workers.Add(1)
					go func() {
						defer workers.Done()
						for client := range jobs {
							offer, e := s.Select(ctx, "customer", client.profile, client.playback)
							if e != nil {
								failures <- e
								continue
							}
							if offer == nil {
								continue
							}
							authorized, e := s.Authorize(ctx, "customer", client.profile, offer.ID)
							if e != nil {
								failures <- e
								continue
							}
							offers <- *authorized
						}
					}()
				}
				workers.Wait()
				close(offers)
				clock.Store(start.Add(2 * time.Second).UnixNano())
				for offer := range offers {
					for repeat := 0; repeat < 2; repeat++ {
						if err = s.Confirm(ctx, "customer", offer.ProfileID, offer.ID, 2000, s.now()); err != nil {
							failures <- err
						}
					}
					if err = s.Finish(ctx, "customer", offer.ProfileID, offer.ID); err != nil {
						failures <- err
					}
				}
				close(failures)
				for failure := range failures {
					t.Error(failure)
				}
				if t.Failed() {
					return
				}
			}
			result, err := s.Orders(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, o := range result {
				want := tc.goal
				wantReach := int64(tc.viewers)
				if tc.mode == "SHARE" {
					want = int64(tc.viewers / tc.companies)
					wantReach = want
				}
				if tc.mode == "REACH" {
					wantReach = tc.goal
				}
				if o.Confirmed != want || o.Impressions != want || o.Reach != wantReach || o.Reserved != 0 {
					t.Fatalf("wrong delivery: %+v", o)
				}
				if tc.mode != "SHARE" && o.Status != "COMPLETED" {
					t.Fatalf("quota did not close: %+v", o)
				}
				t.Logf("%s: %d confirmed, %d distinct profiles, %d pending", tc.mode, o.Confirmed, o.Reach, o.Reserved)
			}
		})
	}
}

func TestPlaybackEligibilityPreventsUnwantedAds(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"not enough playback", `UPDATE audience_profile_clock SET watched_seconds=3599`},
		{"paused", `UPDATE audience_sessions SET state='PAUSED'`},
		{"buffering", `UPDATE audience_sessions SET state='BUFFERING'`},
		{"background", `UPDATE audience_sessions SET foreground=false`},
		{"closed session", `UPDATE audience_sessions SET closed=true`},
		{"stale heartbeat", `UPDATE audience_sessions SET updated_at=updated_at-interval '91 seconds'`},
		{"heartbeat at expiry boundary", `UPDATE audience_sessions SET updated_at=updated_at-interval '90 seconds'`},
		{"missing playback lease", `UPDATE audience_sessions SET lease_expires_at=NULL`},
		{"expired playback lease", `UPDATE audience_sessions SET lease_expires_at=updated_at-interval '1 second'`},
		{"playback lease at expiry boundary", `UPDATE audience_sessions SET lease_expires_at=updated_at`},
		{"entry grace", `UPDATE audience_sessions SET continuous_playing_seconds=29`},
		{"global pause", `UPDATE ad_delivery_policy SET enabled=false`},
		{"unpublished material", `UPDATE ad_campaigns SET published=false`},
		{"archived material", `UPDATE ad_campaigns SET archived_at=now()`},
		{"incompatible target", `UPDATE ad_campaign_targets SET target_type='MOVIE',target_id=md5('another-movie')::uuid`},
		{"age restriction", `UPDATE ad_campaigns SET maturity_level=19`},
		{"outside sold schedule", `UPDATE ad_orders SET starts_at=starts_at+interval '2 hours'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			o := seedOrder(t, s, "IMPRESSIONS", 10)
			s.now = func() time.Time { return o.StartsAt.Add(5 * time.Minute) }
			profile, playback := prepareEngine(t, s)
			if _, err := s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3600`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(ctx, tc.sql); err != nil {
				t.Fatal(err)
			}
			if offer, err := s.Select(ctx, "customer", profile, playback); err != nil || offer != nil {
				t.Fatalf("unexpected ad: %+v %v", offer, err)
			}
			orders, err := s.Orders(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if orders[0].Reserved != 0 || orders[0].Confirmed != 0 {
				t.Fatal(fmt.Sprintf("non eligible viewer consumed quota: %+v", orders[0]))
			}
		})
	}
}

func TestExtendQuotaPreservesConfirmedHistoryAndProfileRules(t *testing.T) {
	for _, mode := range []string{"IMPRESSIONS", "REACH"} {
		t.Run(mode, func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			o := seedOrder(t, s, mode, 4)
			now := o.StartsAt.Add(5 * time.Minute)
			s.now = func() time.Time { return now }
			profile, playback := prepareEngine(t, s)
			if _, err := s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=3700,last_credit_at=$1`, now); err != nil {
				t.Fatal(err)
			}
			offer, err := s.Select(ctx, "customer", profile, playback)
			if err != nil || offer == nil {
				t.Fatalf("first offer: %+v %v", offer, err)
			}
			if _, err = s.Authorize(ctx, "customer", profile, offer.ID); err != nil {
				t.Fatal(err)
			}
			now = now.Add(2 * time.Second)
			if err = s.Confirm(ctx, "customer", profile, offer.ID, 2000, now); err != nil {
				t.Fatal(err)
			}
			if err = s.Finish(ctx, "customer", profile, offer.ID); err != nil {
				t.Fatal(err)
			}
			orders, err := s.Orders(ctx)
			if err != nil {
				t.Fatal(err)
			}
			o = orders[0]
			o.EndsAt = o.EndsAt.Add(2 * time.Hour)
			for h := o.StartsAt; h.Before(o.EndsAt); h = h.Add(time.Hour) {
				o.AllowedHours = append(o.AllowedHours, h)
			}
			change := ScheduleChange{Order: o, RequestID: uuid.NewString()}
			o.ScheduleAllocation = change.allocation()
			review, err := s.Readiness(ctx, o)
			if err != nil || !review.CanActivate {
				t.Fatalf("cannot review extension: %+v %v", review, err)
			}
			o.ReviewSignature, o.AcknowledgedRisks, o.requireReview = review.ReviewSignature, review.RiskCodes, true
			change.Order = o
			if _, err = s.ReprogramOrder(ctx, o.ID, change, "test"); err != nil {
				t.Fatal(err)
			}
			orders, err = s.Orders(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if got := orders[0]; got.Confirmed != 1 || got.Impressions != 1 || got.Reach != 1 || got.Goal != 4 || got.Reserved != 0 || !got.EndsAt.Equal(o.EndsAt) {
				t.Fatalf("history or agreement changed: %+v", got)
			}
			if _, err = s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=7400,last_credit_at=$1`, now); err != nil {
				t.Fatal(err)
			}
			repeat, err := s.Select(ctx, "customer", profile, playback)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "REACH" && repeat != nil {
				t.Fatal("extending schedule forgot that this profile was already reached")
			}
			if mode == "IMPRESSIONS" && repeat == nil {
				t.Fatal("extending schedule prevented a valid next cycle")
			}
		})
	}
}
