package trailer

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"testing"
)

func TestStoreLifecycleBindingDedupAndRetention(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "trailer_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
	if _, err = db.Exec(ctx, `CREATE TABLE profiles(id uuid PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../migrations/000041_trailer_sessions.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	profile := uuid.NewString()
	other := uuid.NewString()
	if _, err = db.Exec(ctx, `INSERT INTO profiles VALUES($1),($2)`, profile, other); err != nil {
		t.Fatal(err)
	}
	store := EventStore{DB: db}
	event := Event{SessionID: uuid.NewString(), ContentID: uuid.NewString(), ContentType: "MOVIE", Kind: "START"}
	if !errors.Is(store.Record(ctx, "a", profile, event, "YOUTUBE", "dQw4w9WgXcQ"), ErrEvent) {
		t.Fatal("start without open accepted")
	}
	event.Kind = "OPEN"
	for i := 0; i < 2; i++ {
		if err = store.Record(ctx, "a", profile, event, "YOUTUBE", "dQw4w9WgXcQ"); err != nil {
			t.Fatal(err)
		}
	}
	if !errors.Is(store.Record(ctx, "a", other, event, "YOUTUBE", "dQw4w9WgXcQ"), ErrEvent) {
		t.Fatal("session reassigned to profile")
	}
	if !errors.Is(store.Record(ctx, "other", profile, event, "YOUTUBE", "dQw4w9WgXcQ"), ErrEvent) {
		t.Fatal("session reassigned to customer")
	}
	if !errors.Is(store.Record(ctx, "a", profile, event, "YOUTUBE", "aaaaaaaaaaa"), ErrEvent) {
		t.Fatal("session reassigned to video")
	}
	for _, kind := range []string{"START", "START", "END", "END"} {
		event.Kind = kind
		if err = store.Record(ctx, "a", profile, event, "YOUTUBE", "dQw4w9WgXcQ"); err != nil {
			t.Fatal(err)
		}
	}
	event.Kind = "ERROR"
	event.ErrorCode = "EXIT"
	if !errors.Is(store.Record(ctx, "a", profile, event, "YOUTUBE", "dQw4w9WgXcQ"), ErrEvent) {
		t.Fatal("ended session changed to error")
	}
	var count int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM trailer_sessions WHERE started_at IS NOT NULL AND ended_at IS NOT NULL AND error_at IS NULL`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if _, err = db.Exec(ctx, `UPDATE trailer_sessions SET opened_at=now()-interval '31 days'`); err != nil {
		t.Fatal(err)
	}
	if err = store.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT count(*) FROM trailer_sessions`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("retention count=%d err=%v", count, err)
	}
}
