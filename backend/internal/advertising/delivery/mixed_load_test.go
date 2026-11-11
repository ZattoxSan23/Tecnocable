package delivery

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tecnocable-go/backend/internal/audience"
	audiencepostgres "tecnocable-go/backend/internal/audience/postgres"
)

// Opt-in because this tests a whole 4,000-profile burst against real PostgreSQL.
// It uses the same disposable schema as the other delivery integration tests.
func TestMixed4000ProfilesNeverOverbillsGoal400(t *testing.T) {
	if os.Getenv("RUN_AD_LOAD_TESTS") != "1" {
		t.Skip("RUN_AD_LOAD_TESTS=1 required")
	}
	s := testStore(t)
	order := seedOrder(t, s, "IMPRESSIONS", 400)
	var clock atomic.Int64
	at := order.StartsAt.Add(5 * time.Minute)
	clock.Store(at.UnixNano())
	s.now = func() time.Time { return time.Unix(0, clock.Load()).UTC() }
	prepareEngine(t, s)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	const viewers = 4000
	const eligible = 600
	initialCredit := 3570
	if os.Getenv("AD_LOAD_REDUCE_INTERVAL") == "1" {
		initialCredit = 1770
		p, e := s.Policy(ctx)
		if e != nil {
			t.Fatal(e)
		}
		p.IntervalSeconds = 1800
		if _, e = s.SetPolicy(ctx, p, "load-test"); e != nil {
			t.Fatal(e)
		}
	}
	_, err := s.db.Exec(ctx, `INSERT INTO profiles(id) SELECT md5('mixed-profile-'||g)::uuid FROM generate_series(1,$1) g;
 `, viewers)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(ctx, `INSERT INTO audience_profile_clock(profile_id,customer_ref,watched_seconds,updated_at) SELECT md5('mixed-profile-'||g)::uuid,'customer',CASE WHEN g<=$3 THEN $4 ELSE 0 END,$1 FROM generate_series(1,$2) g`, at.Add(-30*time.Second), viewers, eligible, initialCredit)
	if err != nil {
		t.Fatal(err)
	}
	if initialCredit == 1770 {
		if _, err = s.db.Exec(ctx, `INSERT INTO ad_profile_cycles(profile_id,interval_seconds,policy_version) SELECT md5('mixed-profile-'||g)::uuid,3600,1 FROM generate_series(1,$1) g`, viewers); err != nil {
			t.Fatal(err)
		}
	}
	_, err = s.db.Exec(ctx, `INSERT INTO audience_sessions(session_id,profile_id,customer_ref,content_type,content_id,state,foreground,last_sequence,elapsed_realtime_ms,started_at,updated_at,lease_expires_at,continuous_playing_seconds) SELECT md5('mixed-session-'||g)::uuid,md5('mixed-profile-'||g)::uuid,'customer','MOVIE',md5('movie')::uuid,'PLAYING',true,1,1000,$1,$1,$2,3570 FROM generate_series(1,$3) g`, at.Add(-30*time.Second), at.Add(90*time.Second), viewers)
	if err != nil {
		t.Fatal(err)
	}
	type viewer struct {
		session, profile string
		expected         float64
	}
	rows, err := s.db.Query(ctx, `SELECT a.session_id::text,a.profile_id::text,c.watched_seconds+30 FROM audience_sessions a JOIN audience_profile_clock c USING(profile_id) WHERE a.last_sequence=1`)
	if err != nil {
		t.Fatal(err)
	}
	jobs := make(chan viewer, viewers)
	for rows.Next() {
		var v viewer
		if err = rows.Scan(&v.session, &v.profile, &v.expected); err != nil {
			t.Fatal(err)
		}
		jobs <- v
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	close(jobs)
	repo := audiencepostgres.NewRepository(s.db)
	repo.Now = s.now
	offers := make(chan Opportunity, eligible)
	failures := make(chan error, viewers*2)
	latencies := make(chan time.Duration, viewers)
	var wg sync.WaitGroup
	started := time.Now()
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range jobs {
				begin := time.Now()
				signal, e := repo.Record(ctx, "customer", audiencepostgres.Event{ProfileID: v.profile, SessionID: v.session, Sequence: 2, ElapsedRealtimeMS: 31000, State: audience.Playing, Foreground: true})
				if e != nil {
					failures <- e
					continue
				}
				if signal.WatchedSeconds != v.expected {
					failures <- fmt.Errorf("total %f seconds; expected %f", signal.WatchedSeconds, v.expected)
					continue
				}
				offer, e := s.Select(ctx, "customer", v.profile, v.session)
				if e != nil {
					failures <- e
					continue
				}
				if offer != nil {
					authorized, e := s.Authorize(ctx, "customer", v.profile, offer.ID)
					if e != nil {
						failures <- e
						continue
					}
					offers <- *authorized
				}
				latencies <- time.Since(begin)
			}
		}()
	}
	wg.Wait()
	close(offers)
	close(latencies)
	// A second real-time tick interleaves confirmations/retries with more audience signals.
	clock.Store(at.Add(2 * time.Second).UnixNano())
	confirmations := make(chan Opportunity, eligible)
	for offer := range offers {
		confirmations <- offer
	}
	close(confirmations)
	offered := len(confirmations)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for offer := range confirmations {
				_, e := repo.Record(ctx, "customer", audiencepostgres.Event{ProfileID: offer.ProfileID, SessionID: offer.PlaybackID, Sequence: 3, ElapsedRealtimeMS: 33000, State: audience.Playing, Foreground: true})
				if e != nil {
					failures <- e
					continue
				}
				for retry := 0; retry < 2; retry++ {
					if e = s.Confirm(ctx, "customer", offer.ProfileID, offer.ID, 2000, s.now()); e != nil {
						failures <- e
					}
				}
				if e = s.Finish(ctx, "customer", offer.ProfileID, offer.ID); e != nil {
					failures <- e
				}
			}
		}()
	}
	wg.Wait()
	close(failures)
	for failure := range failures {
		t.Error(failure)
	}
	if offered != 400 {
		t.Errorf("authorized %d; expected exactly400 from600 eligible", offered)
	}
	orders, err := s.Orders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 1 || orders[0].Confirmed != 400 || orders[0].Reserved != 0 || orders[0].Status != "COMPLETED" {
		t.Fatalf("quota mismatch: %+v", orders)
	}
	var impressions, profiles int
	if err = s.db.QueryRow(ctx, `SELECT count(*),count(DISTINCT profile_id) FROM ad_delivery_opportunities WHERE confirmed_at IS NOT NULL`).Scan(&impressions, &profiles); err != nil {
		t.Fatal(err)
	}
	if impressions != 400 || profiles != 400 {
		t.Fatalf("evidence mismatch: impressions=%d profiles=%d", impressions, profiles)
	}
	values := []time.Duration{}
	for duration := range latencies {
		values = append(values, duration)
	}
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	if len(values) != viewers {
		t.Fatalf("completed %d/%d requests", len(values), viewers)
	}
	stats := s.db.Stat()
	t.Logf("mixed burst: os=%s arch=%s cpus=%d profiles=%d eligible=%d goal=400 elapsed=%s first-phase-p95=%s pool-waits=%d pool-acquire-time=%s in-use=%d", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), viewers, eligible, time.Since(started), values[len(values)*95/100-1], stats.EmptyAcquireCount(), stats.AcquireDuration(), stats.AcquiredConns())
}
