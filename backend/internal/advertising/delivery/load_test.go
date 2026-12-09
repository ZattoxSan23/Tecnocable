package delivery

import (
	"context"
	"fmt"
	"os"
	"sort"
	"sync"
	"tecnocable-go/backend/internal/audience"
	audiencepostgres "tecnocable-go/backend/internal/audience/postgres"
	"testing"
	"time"
)

// A burst of 4000 valid TV signals exercises the same storage path as a
// 4000-viewer installation. All rows live in testStore's disposable schema.
func TestAudience100ProfilesBurst(t *testing.T) { audienceBurst(t, 100) }
func TestAudience4000ProfilesBurst(t *testing.T) {
	if os.Getenv("RUN_AD_LOAD_TESTS") != "1" {
		t.Skip("RUN_AD_LOAD_TESTS=1 required")
	}
	audienceBurst(t, 4000)
}
func TestAudience8000ProfilesBurst(t *testing.T) {
	if os.Getenv("RUN_AD_LOAD_TESTS") != "1" {
		t.Skip("RUN_AD_LOAD_TESTS=1 required")
	}
	audienceBurst(t, 8000)
}
func audienceBurst(t *testing.T, viewers int) {
	s := testStore(t)
	seedOrder(t, s, "IMPRESSIONS", 1)
	now := time.Now().UTC()
	s.now = func() time.Time { return now }
	prepareEngine(t, s)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, err := s.db.Exec(ctx, `INSERT INTO profiles(id) SELECT md5('load-profile-'||g)::uuid FROM generate_series(1,$1) g`, viewers)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(ctx, `INSERT INTO audience_profile_clock(profile_id,customer_ref,watched_seconds,updated_at) SELECT md5('load-profile-'||g)::uuid,'customer',0,$1 FROM generate_series(1,$2) g`, now.Add(-30*time.Second), viewers)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(ctx, `INSERT INTO audience_sessions(session_id,profile_id,customer_ref,content_type,content_id,state,foreground,last_sequence,elapsed_realtime_ms,started_at,updated_at,lease_expires_at) SELECT md5('load-session-'||g)::uuid,md5('load-profile-'||g)::uuid,'customer','MOVIE',md5('movie')::uuid,'PLAYING',true,1,1000,$1,$1,$2 FROM generate_series(1,$3) g`, now.Add(-30*time.Second), now.Add(90*time.Second), viewers)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.db.Query(ctx, `SELECT session_id::text,profile_id::text FROM audience_sessions WHERE last_sequence=1`)
	if err != nil {
		t.Fatal(err)
	}
	type pair struct{ session, profile string }
	jobs := make(chan pair, viewers)
	for rows.Next() {
		var p pair
		if err = rows.Scan(&p.session, &p.profile); err != nil {
			t.Fatal(err)
		}
		jobs <- p
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	close(jobs)
	repo := audiencepostgres.NewRepository(s.db)
	repo.Now = func() time.Time { return now }
	times := make(chan time.Duration, viewers)
	failures := make(chan error, viewers)
	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				at := time.Now()
				v, e := repo.Record(ctx, "customer", audiencepostgres.Event{ProfileID: p.profile, SessionID: p.session, Sequence: 2, ElapsedRealtimeMS: 31000, State: audience.Playing, Foreground: true})
				times <- time.Since(at)
				if e != nil {
					failures <- e
				} else if v.WatchedSeconds != 30 {
					failures <- fmt.Errorf("unexpected watch credit %f", v.WatchedSeconds)
				}
			}
		}()
	}
	wg.Wait()
	close(times)
	close(failures)
	for e := range failures {
		t.Error(e)
	}
	latencies := []time.Duration{}
	for d := range times {
		latencies = append(latencies, d)
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	if len(latencies) != viewers {
		t.Fatalf("processed %d", len(latencies))
	}
	duration := time.Since(start)
	t.Logf("%d-profile burst: elapsed=%s throughput=%.1f/s p95=%s", viewers, duration, float64(viewers)/duration.Seconds(), latencies[viewers*95/100-1])
	var total float64
	if err = s.db.QueryRow(ctx, `SELECT sum(watched_seconds) FROM audience_profile_clock WHERE profile_id IN (SELECT md5('load-profile-'||g)::uuid FROM generate_series(1,$1) g)`, viewers).Scan(&total); err != nil {
		t.Fatal(err)
	}
	if total != float64(viewers*30) {
		t.Fatalf("double/lost credit: %f", total)
	}
}
