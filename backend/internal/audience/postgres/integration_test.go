package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"sync"
	"tecnocable-go/backend/internal/audience"
	"testing"
	"time"
)

func audienceDatabase(t *testing.T) (Repository, string) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "audience_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = root.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); root.Close() })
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
	_, err = db.Exec(ctx, `CREATE TABLE profiles(id uuid PRIMARY KEY,customer_ref text NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../../migrations/000034_audience.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	archiveMigration, err := os.ReadFile("../../../migrations/000036_audience_retention.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(archiveMigration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	profile := uuid.NewString()
	_, err = db.Exec(ctx, `INSERT INTO profiles(id,customer_ref) VALUES($1,'account')`, profile)
	if err != nil {
		t.Fatal(err)
	}
	return NewRepository(db), profile
}

func TestSnapshotSkipsWhenAnotherReplicaHoldsLock(t *testing.T) {
	repo, _ := audienceDatabase(t)
	ctx := context.Background()
	tx, err := repo.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(74162201)`); err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC().Truncate(time.Minute)
	if err := repo.Snapshot(ctx, at); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := repo.DB.QueryRow(ctx, `SELECT count(*) FROM audience_presence_samples`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("concurrent replica wrote %d samples", count)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err := repo.Snapshot(ctx, at); err != nil {
		t.Fatal(err)
	}
	if err := repo.DB.QueryRow(ctx, `SELECT count(*) FROM audience_presence_samples`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one sample after lock release, got %d", count)
	}
}

func TestPostgresConcurrentSessionsUnionAndPersistence(t *testing.T) {
	repo, profile := audienceDatabase(t)
	ctx := context.Background()
	base := time.Now().UTC().Truncate(time.Second)
	a, b := uuid.NewString(), uuid.NewString()
	content := uuid.NewString()
	for _, id := range []string{a, b} {
		if err := repo.RegisterPlayback(ctx, "account", profile, id, "MOVIE", content); err != nil {
			t.Fatal(err)
		}
	}
	repo.Now = func() time.Time { return base }
	for _, id := range []string{a, b} {
		if _, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: id, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Playing, Foreground: true}); err != nil {
			t.Fatal(err)
		}
	}
	repo.Now = func() time.Time { return base.Add(30 * time.Second) }
	var wg sync.WaitGroup
	results := make(chan Result, 2)
	errs := make(chan error, 2)
	for _, id := range []string{a, b} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			v, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: id, Sequence: 2, ElapsedRealtimeMS: 31000, State: audience.Playing, Foreground: true})
			results <- v
			errs <- err
		}(id)
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var got float64
	if err := repo.DB.QueryRow(ctx, `SELECT watched_seconds FROM audience_profile_clock WHERE profile_id=$1`, profile).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != 30 {
		t.Fatalf("union clock=%v want 30", got)
	}
	var contentSeconds float64
	if err := repo.DB.QueryRow(ctx, `SELECT COALESCE(SUM(watched_seconds),0) FROM audience_content_hourly WHERE profile_id=$1`, profile).Scan(&contentSeconds); err != nil {
		t.Fatal(err)
	}
	if contentSeconds != 30 {
		t.Fatalf("content seconds=%v want 30", contentSeconds)
	}
	var starts int64
	if err := repo.DB.QueryRow(ctx, `SELECT COALESCE(SUM(starts),0) FROM audience_content_hourly WHERE profile_id=$1`, profile).Scan(&starts); err != nil {
		t.Fatal(err)
	}
	if starts != 2 {
		t.Fatalf("starts=%v want 2", starts)
	}
	duplicate, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: a, Sequence: 2, ElapsedRealtimeMS: 31000, State: audience.Playing, Foreground: true})
	if err != nil || !duplicate.Duplicate || duplicate.WatchedSeconds != 30 {
		t.Fatalf("duplicate=%+v err=%v", duplicate, err)
	}
	resumed := NewRepository(repo.DB)
	session, err := resumed.PlaybackContext(ctx, "account", profile, a)
	if err != nil || session.WatchedSeconds != 30 {
		t.Fatalf("persistent session=%+v err=%v", session, err)
	}
}

func TestPostgresPauseBufferingAndClosedCannotCredit(t *testing.T) {
	repo, profile := audienceDatabase(t)
	ctx := context.Background()
	base := time.Now().UTC().Truncate(time.Second)
	id := uuid.NewString()
	if err := repo.RegisterPlayback(ctx, "account", profile, id, "CHANNEL", uuid.NewString()); err != nil {
		t.Fatal(err)
	}
	event := Event{ProfileID: profile, SessionID: id, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Playing, Foreground: true}
	repo.Now = func() time.Time { return base }
	if _, err := repo.Record(ctx, "account", event); err != nil {
		t.Fatal(err)
	}
	event.Sequence = 2
	event.ElapsedRealtimeMS = 31000
	event.State = audience.Paused
	repo.Now = func() time.Time { return base.Add(30 * time.Second) }
	if _, err := repo.Record(ctx, "account", event); err != nil {
		t.Fatal(err)
	}
	event.Sequence = 3
	event.ElapsedRealtimeMS = 61000
	event.State = audience.Buffering
	repo.Now = func() time.Time { return base.Add(60 * time.Second) }
	if _, err := repo.Record(ctx, "account", event); err != nil {
		t.Fatal(err)
	}
	event.Sequence = 4
	event.ElapsedRealtimeMS = 91000
	event.State = audience.Playing
	repo.Now = func() time.Time { return base.Add(90 * time.Second) }
	if err := repo.RefreshPlayback(ctx, "account", id); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Record(ctx, "account", event); err != nil {
		t.Fatal(err)
	}
	event.Sequence = 5
	event.ElapsedRealtimeMS = 121000
	repo.Now = func() time.Time { return base.Add(120 * time.Second) }
	if err := repo.RefreshPlayback(ctx, "account", id); err != nil {
		t.Fatal(err)
	}
	result, err := repo.Record(ctx, "account", event)
	if err != nil {
		t.Fatal(err)
	}
	if result.WatchedSeconds != 30 {
		t.Fatalf("credited pause/buffering: %+v", result)
	}
	session, err := repo.PlaybackContext(ctx, "account", profile, id)
	if err != nil {
		t.Fatal(err)
	}
	if session.ContinuousPlayingSeconds != 30 {
		t.Fatalf("continuous=%v want 30", session.ContinuousPlayingSeconds)
	}
	var starts int64
	if err := repo.DB.QueryRow(ctx, `SELECT COALESCE(SUM(starts),0) FROM audience_content_hourly WHERE profile_id=$1`, profile).Scan(&starts); err != nil {
		t.Fatal(err)
	}
	if starts != 1 {
		t.Fatalf("starts after resume=%v want 1", starts)
	}
	if err := repo.ClosePlayback(ctx, "account", id); err != nil {
		t.Fatal(err)
	}
	event.Sequence = 6
	event.ElapsedRealtimeMS = 151000
	repo.Now = func() time.Time { return base.Add(150 * time.Second) }
	if _, err := repo.Record(ctx, "account", event); err != ErrSessionNotFound {
		t.Fatalf("closed event err=%v", err)
	}
}

func TestPostgresNavigationAcrossHourAndSectionChange(t *testing.T) {
	repo, profile := audienceDatabase(t)
	ctx := context.Background()
	base := time.Now().UTC().Truncate(time.Hour).Add(59*time.Minute + 45*time.Second)
	id := uuid.NewString()
	repo.Now = func() time.Time { return base }
	event := Event{ProfileID: profile, SessionID: id, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Browsing, Foreground: true, Section: audience.Home}
	if _, err := repo.Record(ctx, "account", event); err != nil {
		t.Fatal(err)
	}
	repo.Now = func() time.Time { return base.Add(30 * time.Second) }
	event.Sequence = 2
	event.ElapsedRealtimeMS = 31000
	event.Section = audience.Movies
	if _, err := repo.Record(ctx, "account", event); err != nil {
		t.Fatal(err)
	}
	var seconds float64
	var buckets int
	if err := repo.DB.QueryRow(ctx, `SELECT COALESCE(SUM(navigation_seconds),0),COUNT(*) FROM audience_section_hourly WHERE profile_id=$1 AND section='HOME'`, profile).Scan(&seconds, &buckets); err != nil {
		t.Fatal(err)
	}
	if seconds != 30 || buckets != 2 {
		t.Fatalf("HOME seconds=%v buckets=%d", seconds, buckets)
	}
}

func TestPostgresNavigationCountsEntriesNotHeartbeats(t *testing.T) {
	repo, firstProfile := audienceDatabase(t)
	ctx := context.Background()
	secondProfile := uuid.NewString()
	if _, err := repo.DB.Exec(ctx, `INSERT INTO profiles(id,customer_ref) VALUES($1,'account')`, secondProfile); err != nil {
		t.Fatal(err)
	}
	base := time.Now().UTC().Truncate(time.Hour).Add(5 * time.Minute)
	first := Event{ProfileID: firstProfile, SessionID: uuid.NewString(), Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Browsing, Foreground: true, Section: audience.Home}
	record := func(at time.Time, event Event) {
		t.Helper()
		repo.Now = func() time.Time { return at }
		if _, err := repo.Record(ctx, "account", event); err != nil {
			t.Fatal(err)
		}
	}
	record(base, first)
	first.Sequence, first.ElapsedRealtimeMS = 2, 31000
	record(base.Add(30*time.Second), first)
	first.Sequence, first.ElapsedRealtimeMS = 3, 61000
	record(base.Add(60*time.Second), first)
	first.Sequence, first.ElapsedRealtimeMS, first.Section = 4, 91000, audience.Search
	record(base.Add(90*time.Second), first)
	first.Sequence, first.ElapsedRealtimeMS = 5, 121000
	record(base.Add(120*time.Second), first)
	first.Sequence, first.ElapsedRealtimeMS, first.State, first.Foreground = 6, 151000, audience.Background, false
	record(base.Add(150*time.Second), first)
	first.Sequence, first.ElapsedRealtimeMS, first.State, first.Foreground, first.Section = 7, 181000, audience.Browsing, true, audience.Home
	record(base.Add(180*time.Second), first)
	first.Sequence, first.ElapsedRealtimeMS = 8, 211000
	record(base.Add(210*time.Second), first)
	repo.Now = func() time.Time { return base.Add(210 * time.Second) }
	if result, err := repo.Record(ctx, "account", first); err != nil || !result.Duplicate {
		t.Fatalf("duplicate result=%+v err=%v", result, err)
	}
	second := Event{ProfileID: secondProfile, SessionID: uuid.NewString(), Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Browsing, Foreground: true, Section: audience.Home}
	record(base.Add(30*time.Second), second)
	second.Sequence, second.ElapsedRealtimeMS = 2, 31000
	record(base.Add(60*time.Second), second)
	for _, tc := range []struct {
		section  string
		seconds  float64
		visits   int64
		profiles int64
	}{
		{"HOME", 150, 3, 2},
		{"SEARCH", 60, 1, 1},
	} {
		var seconds float64
		var visits, profiles int64
		if err := repo.DB.QueryRow(ctx, `SELECT SUM(navigation_seconds),SUM(visits),COUNT(DISTINCT profile_id) FROM audience_section_hourly WHERE section=$1`, tc.section).Scan(&seconds, &visits, &profiles); err != nil {
			t.Fatal(err)
		}
		if seconds != tc.seconds || visits != tc.visits || profiles != tc.profiles {
			t.Fatalf("%s seconds=%v visits=%d profiles=%d", tc.section, seconds, visits, profiles)
		}
	}
}

func TestPostgresPlaybackOpenedFromSearchCountsAsConsumption(t *testing.T) {
	repo, profile := audienceDatabase(t)
	ctx := context.Background()
	base := time.Now().UTC().Truncate(time.Hour).Add(5 * time.Minute)
	navigation := Event{ProfileID: profile, SessionID: uuid.NewString(), Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Browsing, Foreground: true, Section: audience.Search}
	repo.Now = func() time.Time { return base }
	if _, err := repo.Record(ctx, "account", navigation); err != nil {
		t.Fatal(err)
	}
	navigation.Sequence, navigation.ElapsedRealtimeMS = 2, 31000
	repo.Now = func() time.Time { return base.Add(30 * time.Second) }
	if _, err := repo.Record(ctx, "account", navigation); err != nil {
		t.Fatal(err)
	}
	navigation.Sequence, navigation.ElapsedRealtimeMS, navigation.State, navigation.Foreground = 3, 61000, audience.Background, false
	repo.Now = func() time.Time { return base.Add(60 * time.Second) }
	if _, err := repo.Record(ctx, "account", navigation); err != nil {
		t.Fatal(err)
	}
	playbackID, contentID := uuid.NewString(), uuid.NewString()
	if err := repo.RegisterPlayback(ctx, "account", profile, playbackID, "MOVIE", contentID); err != nil {
		t.Fatal(err)
	}
	playback := Event{ProfileID: profile, SessionID: playbackID, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Playing, Foreground: true}
	if _, err := repo.Record(ctx, "account", playback); err != nil {
		t.Fatal(err)
	}
	playback.Sequence, playback.ElapsedRealtimeMS = 2, 31000
	repo.Now = func() time.Time { return base.Add(90 * time.Second) }
	if _, err := repo.Record(ctx, "account", playback); err != nil {
		t.Fatal(err)
	}
	var navigationSeconds, watchedSeconds float64
	if err := repo.DB.QueryRow(ctx, `SELECT SUM(navigation_seconds) FROM audience_section_hourly WHERE profile_id=$1 AND section='SEARCH'`, profile).Scan(&navigationSeconds); err != nil {
		t.Fatal(err)
	}
	if err := repo.DB.QueryRow(ctx, `SELECT SUM(watched_seconds) FROM audience_content_hourly WHERE profile_id=$1 AND content_id=$2`, profile, contentID).Scan(&watchedSeconds); err != nil {
		t.Fatal(err)
	}
	if navigationSeconds != 60 || watchedSeconds != 30 {
		t.Fatalf("search navigation=%v, movie consumption=%v", navigationSeconds, watchedSeconds)
	}
}

func TestPostgresSnapshotDeduplicatesProfileAndPersistsMinute(t *testing.T) {
	repo, profile := audienceDatabase(t)
	ctx := context.Background()
	base := time.Now().UTC().Truncate(time.Minute)
	for i, id := range []string{uuid.NewString(), uuid.NewString()} {
		at := base.Add(time.Duration(i*10-10) * time.Second)
		repo.Now = func() time.Time { return at }
		typ := "MOVIE"
		if i == 1 {
			typ = "CHANNEL"
		}
		if err := repo.RegisterPlayback(ctx, "account", profile, id, typ, uuid.NewString()); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: id, Sequence: 1, ElapsedRealtimeMS: 1, State: audience.Playing, Foreground: true}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Snapshot(ctx, base.Add(5*time.Second)); err != nil {
		t.Fatal(err)
	}
	var profiles, sessions, channels, movies int
	if err := repo.DB.QueryRow(ctx, `SELECT playing_profiles,playing_sessions,channel_profiles,movie_profiles FROM audience_presence_samples WHERE minute=$1`, base).Scan(&profiles, &sessions, &channels, &movies); err != nil {
		t.Fatal(err)
	}
	if profiles != 1 || sessions != 2 || channels != 1 || movies != 0 {
		t.Fatalf("profiles=%d sessions=%d channels=%d movies=%d", profiles, sessions, channels, movies)
	}
}

func TestPostgresExpiredPlaybackLeaseRejectsSignalUntilHeartbeat(t *testing.T) {
	repo, profile := audienceDatabase(t)
	ctx := context.Background()
	base := time.Now().UTC().Truncate(time.Second)
	repo.Now = func() time.Time { return base }
	id := uuid.NewString()
	if err := repo.RegisterPlayback(ctx, "account", profile, id, "CHANNEL", uuid.NewString()); err != nil {
		t.Fatal(err)
	}
	repo.Now = func() time.Time { return base.Add(91 * time.Second) }
	event := Event{ProfileID: profile, SessionID: id, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Playing, Foreground: true}
	if _, err := repo.Record(ctx, "account", event); err != ErrSessionNotFound {
		t.Fatalf("expired lease err=%v", err)
	}
	if err := repo.RefreshPlayback(ctx, "account", id); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Record(ctx, "account", event); err != nil {
		t.Fatalf("refreshed lease err=%v", err)
	}
}

func TestPostgresAttributesOverlappingViewingToMostRecentPlayingSession(t *testing.T) {
	for _, first := range []string{"older", "newer"} {
		t.Run(first, func(t *testing.T) {
			repo, profile := audienceDatabase(t)
			ctx := context.Background()
			base := time.Now().UTC().Truncate(time.Second)
			older, newer := uuid.NewString(), uuid.NewString()
			olderContent, newerContent := uuid.NewString(), uuid.NewString()
			repo.Now = func() time.Time { return base.Add(-10 * time.Second) }
			if err := repo.RegisterPlayback(ctx, "account", profile, older, "MOVIE", olderContent); err != nil {
				t.Fatal(err)
			}
			if _, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: older, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Playing, Foreground: true}); err != nil {
				t.Fatal(err)
			}
			repo.Now = func() time.Time { return base }
			if err := repo.RegisterPlayback(ctx, "account", profile, newer, "CHANNEL", newerContent); err != nil {
				t.Fatal(err)
			}
			if _, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: newer, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Playing, Foreground: true}); err != nil {
				t.Fatal(err)
			}
			repo.Now = func() time.Time { return base.Add(30 * time.Second) }
			ids := []string{older, newer}
			if first == "newer" {
				ids[0], ids[1] = ids[1], ids[0]
			}
			for _, id := range ids {
				if _, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: id, Sequence: 2, ElapsedRealtimeMS: 31000, State: audience.Playing, Foreground: true}); err != nil {
					t.Fatal(err)
				}
			}
			var watched float64
			err := repo.DB.QueryRow(ctx, `SELECT COALESCE(SUM(watched_seconds),0) FROM audience_content_hourly WHERE content_id=$1`, newerContent).Scan(&watched)
			if err != nil {
				t.Fatal(err)
			}
			if watched != 30 {
				t.Fatalf("newer content watched=%v want 30", watched)
			}
		})
	}
}

func TestPostgresSplitsCreditWhenNewerPlaybackStartsInsideInterval(t *testing.T) {
	repo, profile := audienceDatabase(t)
	ctx := context.Background()
	base := time.Now().UTC().Truncate(time.Second)
	a, b := uuid.NewString(), uuid.NewString()
	contentA, contentB := uuid.NewString(), uuid.NewString()
	repo.Now = func() time.Time { return base }
	if err := repo.RegisterPlayback(ctx, "account", profile, a, "MOVIE", contentA); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: a, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Playing, Foreground: true}); err != nil {
		t.Fatal(err)
	}
	repo.Now = func() time.Time { return base.Add(20 * time.Second) }
	if err := repo.RegisterPlayback(ctx, "account", profile, b, "CHANNEL", contentB); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: b, Sequence: 1, ElapsedRealtimeMS: 1000, State: audience.Playing, Foreground: true}); err != nil {
		t.Fatal(err)
	}
	repo.Now = func() time.Time { return base.Add(30 * time.Second) }
	result, err := repo.Record(ctx, "account", Event{ProfileID: profile, SessionID: a, Sequence: 2, ElapsedRealtimeMS: 31000, State: audience.Playing, Foreground: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.WatchedSeconds != 30 {
		t.Fatalf("global=%v want 30", result.WatchedSeconds)
	}
	for _, tc := range []struct {
		id   string
		want float64
	}{{contentA, 20}, {contentB, 10}} {
		var got float64
		if err := repo.DB.QueryRow(ctx, `SELECT COALESCE(SUM(watched_seconds),0) FROM audience_content_hourly WHERE content_id=$1`, tc.id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("content=%s got=%v want=%v", tc.id, got, tc.want)
		}
	}
}

func TestPostgresArchivesAnonymousAggregatesBeforeRemovingProfileDetail(t *testing.T) {
	repo, profile := audienceDatabase(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Hour)
	old := now.Add(-91 * 24 * time.Hour)
	content := uuid.NewString()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO audience_hourly(hour,watched_seconds,starts) VALUES($1,30,1)`, []any{old}},
		{`INSERT INTO audience_hourly_profiles(hour,profile_id) VALUES($1,$2)`, []any{old, profile}},
		{`INSERT INTO audience_section_hourly(hour,section,profile_id,navigation_seconds,visits) VALUES($1,'HOME',$2,15,1)`, []any{old, profile}},
		{`INSERT INTO audience_content_hourly(hour,content_type,content_id,profile_id,watched_seconds,starts) VALUES($1,'MOVIE',$2,$3,30,1)`, []any{old, content, profile}},
	} {
		if _, err := repo.DB.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	ancient := now.AddDate(-2, 0, -1).Truncate(time.Hour)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO audience_hourly(hour,watched_seconds) VALUES($1,1)`, []any{ancient}},
		{`INSERT INTO audience_section_archive(hour,section,navigation_seconds) VALUES($1,'HOME',1)`, []any{ancient}},
		{`INSERT INTO audience_content_archive(hour,content_type,content_id,watched_seconds) VALUES($1,'MOVIE',$2,1)`, []any{ancient, content}},
	} {
		if _, err := repo.DB.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Snapshot(ctx, now); err != nil {
		t.Fatal(err)
	}
	if err := repo.Snapshot(ctx, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	var hourly, sections, contents float64
	if err := repo.DB.QueryRow(ctx, `SELECT watched_seconds FROM audience_hourly WHERE hour=$1`, old).Scan(&hourly); err != nil {
		t.Fatal(err)
	}
	if err := repo.DB.QueryRow(ctx, `SELECT navigation_seconds FROM audience_section_archive WHERE hour=$1 AND section='HOME'`, old).Scan(&sections); err != nil {
		t.Fatal(err)
	}
	if err := repo.DB.QueryRow(ctx, `SELECT watched_seconds FROM audience_content_archive WHERE hour=$1 AND content_id=$2`, old, content).Scan(&contents); err != nil {
		t.Fatal(err)
	}
	if hourly != 30 || sections != 15 || contents != 30 {
		t.Fatalf("archived global=%v sections=%v contents=%v", hourly, sections, contents)
	}
	var detail int
	if err := repo.DB.QueryRow(ctx, `SELECT (SELECT COUNT(*) FROM audience_hourly_profiles WHERE hour=$1)+(SELECT COUNT(*) FROM audience_section_hourly WHERE hour=$1)+(SELECT COUNT(*) FROM audience_content_hourly WHERE hour=$1)`, old).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if detail != 0 {
		t.Fatalf("profile detail retained=%d", detail)
	}
	var retained int
	if err := repo.DB.QueryRow(ctx, `SELECT (SELECT COUNT(*) FROM audience_hourly WHERE hour=$1)+(SELECT COUNT(*) FROM audience_section_archive WHERE hour=$1)+(SELECT COUNT(*) FROM audience_content_archive WHERE hour=$1)`, ancient).Scan(&retained); err != nil {
		t.Fatal(err)
	}
	if retained != 0 {
		t.Fatalf("anonymous aggregates older than 24 months retained=%d", retained)
	}
}
