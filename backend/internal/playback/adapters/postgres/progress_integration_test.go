package postgres

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/playback/domain"
)

func TestProgressDoesNotRegressWhenWritesArriveOutOfOrder(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "progress_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		root.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = root.Exec(context.Background(), "DROP SCHEMA "+quoted+" CASCADE")
		root.Close()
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
	if _, err = db.Exec(ctx, `CREATE TABLE playback_progress (
		profile_id uuid NOT NULL, content_type text NOT NULL, content_id uuid NOT NULL,
		position_seconds bigint NOT NULL, duration_seconds bigint NOT NULL,
		updated_at timestamptz NOT NULL, completed boolean NOT NULL,
		PRIMARY KEY (profile_id, content_type, content_id))`); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	newer := domain.Progress{
		ProfileID: uuid.NewString(), ContentType: domain.ContentMovie,
		ContentID: uuid.NewString(), PositionSec: 90, DurationSec: 100,
		UpdatedAt: time.Now().UTC().Truncate(time.Second), Completed: true,
	}
	older := newer
	older.PositionSec = 20
	older.Completed = false
	older.UpdatedAt = newer.UpdatedAt.Add(-time.Second)
	if err := repo.UpsertProgress(ctx, newer); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertProgress(ctx, older); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetProgress(ctx, newer.ProfileID, newer.ContentType, newer.ContentID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PositionSec != newer.PositionSec || !got.Completed || !got.UpdatedAt.Equal(newer.UpdatedAt) {
		t.Fatalf("older request replaced progress: %+v", got)
	}
	if _, err = db.Exec(ctx, `CREATE TABLE movie_profile_views (
		profile_id uuid NOT NULL, movie_id uuid NOT NULL, qualified_at timestamptz NOT NULL,
		PRIMARY KEY (profile_id, movie_id));
		CREATE TABLE movie_view_stats (
		movie_id uuid PRIMARY KEY, qualified_view_count bigint NOT NULL,
		last_qualified_view_at timestamptz NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertProgressAndQualifyMovieView(ctx, newer); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertProgressAndQualifyMovieView(ctx, older); err != nil {
		t.Fatal(err)
	}
	var views int64
	if err := db.QueryRow(ctx, `SELECT qualified_view_count FROM movie_view_stats WHERE movie_id=$1`, newer.ContentID).Scan(&views); err != nil {
		t.Fatal(err)
	}
	if views != 1 {
		t.Fatalf("qualified views=%d, want 1", views)
	}
	// A delayed qualified signal cannot count a view after a newer seek/reset.
	newer.ContentID = uuid.NewString()
	newer.PositionSec = 10
	newer.Completed = false
	older.ContentID = newer.ContentID
	older.PositionSec = 120
	if err := repo.UpsertProgress(ctx, newer); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertProgressAndQualifyMovieView(ctx, older); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM movie_profile_views WHERE movie_id=$1`, newer.ContentID).Scan(&views); err != nil {
		t.Fatal(err)
	}
	if views != 0 {
		t.Fatalf("stale qualified view count=%d, want 0", views)
	}
}
