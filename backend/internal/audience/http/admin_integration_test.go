package http

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAdminQueriesAgainstPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "audience_admin_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
	_, err = db.Exec(ctx, `CREATE TABLE profiles(id uuid PRIMARY KEY,customer_ref text NOT NULL);CREATE TABLE movies(id uuid PRIMARY KEY,title text);CREATE TABLE episodes(id uuid PRIMARY KEY,title text);CREATE TABLE channels(id uuid PRIMARY KEY,name text)`)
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
	content := uuid.NewString()
	now := time.Date(2026, 9, 26, 20, 30, 0, 0, time.UTC)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO profiles(id,customer_ref) VALUES($1,'account')`, []any{profile}},
		{`INSERT INTO movies(id,title) VALUES($1,'Película')`, []any{content}},
		{`INSERT INTO audience_hourly(hour,watched_seconds,starts) VALUES($1,30,1)`, []any{now.Truncate(time.Hour)}},
		{`INSERT INTO audience_hourly_profiles(hour,profile_id) VALUES($1,$2)`, []any{now.Truncate(time.Hour), profile}},
		{`INSERT INTO audience_content_hourly(hour,content_type,content_id,profile_id,watched_seconds,starts) VALUES($1,'MOVIE',$2,$3,30,1)`, []any{now.Truncate(time.Hour), content, profile}},
		{`INSERT INTO audience_section_hourly(hour,section,profile_id,navigation_seconds,visits) VALUES($1,'HOME',$2,10,1)`, []any{now.Truncate(time.Hour), profile}},
		{`INSERT INTO audience_presence_samples(minute,sampled_at,playing_profiles,playing_accounts,playing_sessions,browsing_profiles,paused_sessions,buffering_sessions,channel_profiles,movie_profiles,episode_profiles) VALUES($1,$1,3,2,3,0,0,0,1,2,0)`, []any{now.Truncate(time.Hour)}},
	} {
		if _, err = db.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	h := NewAdminHandler(db)
	h.Now = func() time.Time { return now }
	query := fmt.Sprintf("?from=%s&to=%s", now.Truncate(time.Hour).Add(-time.Hour).Format(time.RFC3339), now.Format(time.RFC3339))
	for _, tc := range []struct {
		name  string
		serve func(nethttp.ResponseWriter, *nethttp.Request)
	}{{"timeseries", h.Timeseries}, {"sections", h.Sections}, {"contents", h.Contents}, {"insights", h.Insights}, {"export.csv", h.CSV}, {"live", h.Live}} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/v1/admin/audience/"+tc.name+query, nil)
			w := httptest.NewRecorder()
			tc.serve(w, req)
			if w.Code != 200 {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			if w.Body.Len() == 0 {
				t.Fatal("empty response")
			}
		})
	}
	req := httptest.NewRequest("GET", "/v1/admin/audience/timeseries"+query, nil)
	w := httptest.NewRecorder()
	h.Timeseries(w, req)
	if !strings.Contains(w.Body.String(), `"observed_peak_profiles":3`) || !strings.Contains(w.Body.String(), `"average_playing_profiles":3`) {
		t.Fatalf("missing sampled peak/mean: %s", w.Body.String())
	}
	_, err = db.Exec(ctx, `INSERT INTO audience_hourly(hour,watched_seconds,starts) VALUES($1,10,1)`, now.Truncate(time.Hour).Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO audience_hourly_profiles(hour,profile_id) VALUES($1,$2)`, now.Truncate(time.Hour).Add(-time.Hour), profile)
	if err != nil {
		t.Fatal(err)
	}
	dayQuery := fmt.Sprintf("?from=%s&to=%s&step=day", now.Truncate(time.Hour).Add(-2*time.Hour).Format(time.RFC3339), now.Format(time.RFC3339))
	req = httptest.NewRequest("GET", "/v1/admin/audience/timeseries"+dayQuery, nil)
	w = httptest.NewRecorder()
	h.Timeseries(w, req)
	var day struct {
		UniqueProfiles *int64 `json:"unique_profiles"`
		Points         []struct {
			UniqueProfiles *int64 `json:"unique_profiles"`
		} `json:"points"`
	}
	if w.Code != 200 {
		t.Fatalf("day status=%d body=%s", w.Code, w.Body.String())
	}
	if err = json.Unmarshal(w.Body.Bytes(), &day); err != nil {
		t.Fatal(err)
	}
	if day.UniqueProfiles == nil || *day.UniqueProfiles != 1 || len(day.Points) != 1 || day.Points[0].UniqueProfiles == nil || *day.Points[0].UniqueProfiles != 1 {
		t.Fatalf("day uniques=%+v", day)
	}
	for i := 0; i < 100; i++ {
		_, err = db.Exec(ctx, `INSERT INTO audience_content_hourly(hour,content_type,content_id,profile_id,watched_seconds,starts) VALUES($1,'CHANNEL',$2,$3,100,1)`, now.Truncate(time.Hour), uuid.NewString(), profile)
		if err != nil {
			t.Fatal(err)
		}
	}
	req = httptest.NewRequest("GET", "/v1/admin/audience/contents"+query, nil)
	w = httptest.NewRecorder()
	h.Contents(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"totals_by_type"`) {
		t.Fatalf("missing type totals: status=%d body=%s", w.Code, w.Body.String())
	}
	var recent struct {
		Contents []any `json:"contents"`
		Totals   []struct {
			ContentType    string  `json:"content_type"`
			WatchedSeconds float64 `json:"watched_seconds"`
		} `json:"totals_by_type"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &recent); err != nil {
		t.Fatal(err)
	}
	if len(recent.Contents) != 100 {
		t.Fatalf("top contents=%d want 100", len(recent.Contents))
	}
	var movieTotal float64
	for _, v := range recent.Totals {
		if v.ContentType == "MOVIE" {
			movieTotal = v.WatchedSeconds
		}
	}
	if movieTotal != 30 {
		t.Fatalf("movie total=%v want 30 outside top100", movieTotal)
	}
	// Search must happen before the top-100 cap, with accent-insensitive matching.
	for _, suffix := range []string{"&q=pelicula", "&content_type=MOVIE"} {
		filtered := httptest.NewRecorder()
		h.Contents(filtered, httptest.NewRequest("GET", "/v1/admin/audience/contents"+query+suffix, nil))
		var result struct {
			Contents []struct {
				ID string `json:"content_id"`
			} `json:"contents"`
		}
		if filtered.Code != 200 || json.Unmarshal(filtered.Body.Bytes(), &result) != nil || len(result.Contents) != 1 || result.Contents[0].ID != content {
			t.Fatalf("search outside top 100 %s: status=%d body=%s", suffix, filtered.Code, filtered.Body.String())
		}
	}
	old := now.Add(-91 * 24 * time.Hour).Truncate(time.Hour)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO audience_hourly(hour,watched_seconds,starts) VALUES($1,40,1)`, []any{old}},
		{`INSERT INTO audience_section_archive(hour,section,navigation_seconds,visits) VALUES($1,'HOME',10,1)`, []any{old}},
		{`INSERT INTO audience_content_archive(hour,content_type,content_id,watched_seconds,starts) VALUES($1,'MOVIE',$2,40,1)`, []any{old, content}},
	} {
		if _, err = db.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	oldQuery := fmt.Sprintf("?from=%s&to=%s", old.Format(time.RFC3339), old.Add(time.Hour).Format(time.RFC3339))
	for _, tc := range []struct {
		name  string
		serve func(nethttp.ResponseWriter, *nethttp.Request)
	}{{"timeseries", h.Timeseries}, {"sections", h.Sections}, {"contents", h.Contents}} {
		req = httptest.NewRequest("GET", "/v1/admin/audience/"+tc.name+oldQuery, nil)
		w = httptest.NewRecorder()
		tc.serve(w, req)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"unique_profiles":null`) {
			t.Fatalf("archived %s uniques inferred: status=%d body=%s", tc.name, w.Code, w.Body.String())
		}
	}
	// Today in Peru includes the partial current hour. Last 24 complete hours
	// excludes it and includes the hour at the lower boundary instead.
	previousHour := now.Truncate(time.Hour).Add(-time.Hour)
	lowerBoundary := now.Truncate(time.Hour).Add(-24 * time.Hour)
	for _, item := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO audience_hourly(hour,watched_seconds,starts) VALUES($1,60,1) ON CONFLICT(hour) DO UPDATE SET watched_seconds=audience_hourly.watched_seconds+60,starts=audience_hourly.starts+1`, []any{previousHour}},
		{`INSERT INTO audience_hourly(hour,watched_seconds,starts) VALUES($1,40,1)`, []any{lowerBoundary}},
		{`INSERT INTO audience_hourly_profiles(hour,profile_id) VALUES($1,$2)`, []any{lowerBoundary, profile}},
		{`INSERT INTO audience_section_hourly(hour,section,profile_id,navigation_seconds,visits) VALUES($1,'HOME',$2,120,2)`, []any{previousHour, profile}},
		{`INSERT INTO audience_section_hourly(hour,section,profile_id,navigation_seconds,visits) VALUES($1,'HOME',$2,60,1)`, []any{lowerBoundary, profile}},
		{`INSERT INTO audience_content_hourly(hour,content_type,content_id,profile_id,watched_seconds,starts) VALUES($1,'MOVIE',$2,$3,60,1)`, []any{previousHour, content, profile}},
		{`INSERT INTO audience_content_hourly(hour,content_type,content_id,profile_id,watched_seconds,starts) VALUES($1,'MOVIE',$2,$3,40,1)`, []any{lowerBoundary, content, profile}},
	} {
		if _, err = db.Exec(ctx, item.sql, item.args...); err != nil {
			t.Fatal(err)
		}
	}
	peru, err := time.LoadLocation("America/Lima")
	if err != nil {
		t.Fatal(err)
	}
	localNow := now.In(peru)
	todayStart := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, peru)
	for _, tc := range []struct {
		name, query    string
		sectionSeconds float64
		movieSeconds   float64
		watchedSeconds float64
	}{
		{"today_peru", fmt.Sprintf("?from=%s&to=%s", todayStart.Format(time.RFC3339), now.Format(time.RFC3339)), 130, 90, 100},
		{"last_24_complete", fmt.Sprintf("?from=%s&to=%s", lowerBoundary.Format(time.RFC3339), now.Truncate(time.Hour).Format(time.RFC3339)), 180, 100, 110},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sectionsResponse := httptest.NewRecorder()
			h.Sections(sectionsResponse, httptest.NewRequest("GET", "/v1/admin/audience/sections"+tc.query, nil))
			var sections struct {
				Sections []struct {
					NavigationSeconds float64 `json:"navigation_seconds"`
					UniqueProfiles    *int64  `json:"unique_profiles"`
					Visits            int64   `json:"visits"`
				} `json:"sections"`
			}
			if sectionsResponse.Code != 200 || json.Unmarshal(sectionsResponse.Body.Bytes(), &sections) != nil || len(sections.Sections) != 1 || sections.Sections[0].NavigationSeconds != tc.sectionSeconds || sections.Sections[0].UniqueProfiles == nil || *sections.Sections[0].UniqueProfiles != 1 || sections.Sections[0].Visits != 3 {
				t.Fatalf("sections status=%d body=%s", sectionsResponse.Code, sectionsResponse.Body.String())
			}
			contentsResponse := httptest.NewRecorder()
			h.Contents(contentsResponse, httptest.NewRequest("GET", "/v1/admin/audience/contents"+tc.query+"&content_type=MOVIE", nil))
			var contents struct {
				Contents []struct {
					WatchedSeconds float64 `json:"watched_seconds"`
					UniqueProfiles *int64  `json:"unique_profiles"`
				} `json:"contents"`
			}
			if contentsResponse.Code != 200 || json.Unmarshal(contentsResponse.Body.Bytes(), &contents) != nil || len(contents.Contents) != 1 || contents.Contents[0].WatchedSeconds != tc.movieSeconds || contents.Contents[0].UniqueProfiles == nil || *contents.Contents[0].UniqueProfiles != 1 {
				t.Fatalf("contents status=%d body=%s", contentsResponse.Code, contentsResponse.Body.String())
			}
			insightsResponse := httptest.NewRecorder()
			h.Insights(insightsResponse, httptest.NewRequest("GET", "/v1/admin/audience/insights"+tc.query, nil))
			var insights struct {
				WatchedSeconds float64 `json:"watched_seconds"`
				SampleProfiles *int64  `json:"sample_profiles"`
			}
			if insightsResponse.Code != 200 || json.Unmarshal(insightsResponse.Body.Bytes(), &insights) != nil || insights.WatchedSeconds != tc.watchedSeconds || insights.SampleProfiles == nil || *insights.SampleProfiles != 1 {
				t.Fatalf("insights status=%d body=%s", insightsResponse.Code, insightsResponse.Body.String())
			}
		})
	}
	t.Run("peru_midnight_boundary", func(t *testing.T) {
		now = time.Date(2026, 10, 4, 1, 3, 0, 0, time.UTC) // 20:03 on October 3 in Peru.
		for _, item := range []struct {
			hour    time.Time
			seconds float64
		}{
			{time.Date(2026, 10, 3, 3, 0, 0, 0, time.UTC), 25},  // Previous Peru day; only in last 24 hours.
			{time.Date(2026, 10, 3, 20, 0, 0, 0, time.UTC), 35}, // In both ranges.
			{time.Date(2026, 10, 4, 1, 0, 0, 0, time.UTC), 45},  // Partial hour; only in today.
		} {
			if _, err := db.Exec(ctx, `INSERT INTO audience_section_hourly(hour,section,profile_id,navigation_seconds,visits) VALUES($1,'SEARCH',$2,$3,1)`, item.hour, profile, item.seconds); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(ctx, `INSERT INTO audience_content_hourly(hour,content_type,content_id,profile_id,watched_seconds,starts) VALUES($1,'MOVIE',$2,$3,$4,1)`, item.hour, content, profile, item.seconds); err != nil {
				t.Fatal(err)
			}
		}
		for _, tc := range []struct {
			name, query string
			seconds     float64
		}{
			{"today", "?from=2026-10-03T05:00:00Z&to=2026-10-04T01:03:00Z", 80},
			{"last_24", "?from=2026-10-03T01:00:00Z&to=2026-10-04T01:00:00Z", 60},
		} {
			t.Run(tc.name, func(t *testing.T) {
				sectionsResponse := httptest.NewRecorder()
				h.Sections(sectionsResponse, httptest.NewRequest("GET", "/v1/admin/audience/sections"+tc.query, nil))
				var sections struct {
					Sections []struct {
						NavigationSeconds float64 `json:"navigation_seconds"`
					} `json:"sections"`
				}
				if sectionsResponse.Code != 200 || json.Unmarshal(sectionsResponse.Body.Bytes(), &sections) != nil || len(sections.Sections) != 1 || sections.Sections[0].NavigationSeconds != tc.seconds {
					t.Fatalf("sections status=%d body=%s", sectionsResponse.Code, sectionsResponse.Body.String())
				}
				contentsResponse := httptest.NewRecorder()
				h.Contents(contentsResponse, httptest.NewRequest("GET", "/v1/admin/audience/contents"+tc.query+"&content_type=MOVIE", nil))
				var contents struct {
					Contents []struct {
						WatchedSeconds float64 `json:"watched_seconds"`
					} `json:"contents"`
				}
				if contentsResponse.Code != 200 || json.Unmarshal(contentsResponse.Body.Bytes(), &contents) != nil || len(contents.Contents) != 1 || contents.Contents[0].WatchedSeconds != tc.seconds {
					t.Fatalf("contents status=%d body=%s", contentsResponse.Code, contentsResponse.Body.String())
				}
			})
		}
	})
}
