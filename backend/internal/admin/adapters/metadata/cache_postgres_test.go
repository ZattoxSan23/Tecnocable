package metadata

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPostgresCachePersistsResponseAndExpiry(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	schema := "metadata_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	isolated, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer isolated.Close()
	migration, err := os.ReadFile("../../../../migrations/000040_metadata_response_cache.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = isolated.Exec(ctx, strings.Split(string(migration), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	cache := PostgresResponseCache{Database: isolated}
	original := CachedResponse{Status: 200, Body: []byte(`{"id":123}`), FetchedAt: time.Now().UTC().Truncate(time.Microsecond), ExpiresAt: time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)}
	if err = cache.Save(ctx, "identity", original); err != nil {
		t.Fatal(err)
	}
	restored, err := (PostgresResponseCache{Database: isolated}).Load(ctx, "identity")
	if err != nil {
		t.Fatal(err)
	}
	if string(restored.Body) != string(original.Body) || !restored.ExpiresAt.Equal(original.ExpiresAt) || !restored.FetchedAt.Equal(original.FetchedAt) {
		t.Fatalf("restored=%+v", restored)
	}
	original.Status = 429
	original.Body = []byte("limited")
	if err = cache.Save(ctx, "identity", original); err != nil {
		t.Fatal(err)
	}
	restored, err = cache.Load(ctx, "identity")
	if err != nil || restored.Status != 429 {
		t.Fatalf("upsert=%+v err=%v", restored, err)
	}
}
