package postgres

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAdultPINMigrationCopiesOnlyPrincipalAndRollsBackSafely(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required for PostgreSQL integration")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	schema := pgx.Identifier{"adult_pin_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")}.Sanitize()
	if _, err := tx.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SET LOCAL search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`CREATE TABLE profiles(id UUID PRIMARY KEY, customer_ref TEXT NOT NULL, is_principal BOOLEAN NOT NULL, profile_type TEXT NOT NULL)`,
		`CREATE TABLE parental_pins(customer_ref TEXT PRIMARY KEY, pin_hash TEXT NOT NULL, updated_at TIMESTAMPTZ NOT NULL DEFAULT now())`,
	} {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	principal, secondary, noPIN, noPrincipal, teenPrincipal := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	for _, row := range []struct {
		id, customer, kind string
		principal          bool
	}{
		{principal, "with-pin", "ADULT", true}, {secondary, "with-pin", "ADULT", false},
		{noPIN, "without-pin", "ADULT", true}, {noPrincipal, "orphan", "ADULT", false},
		{teenPrincipal, "teen-principal", "TEEN", true},
	} {
		if _, err := tx.Exec(ctx, `INSERT INTO profiles(id,customer_ref,is_principal,profile_type) VALUES($1,$2,$3,$4)`, row.id, row.customer, row.principal, row.kind); err != nil {
			t.Fatal(err)
		}
	}
	for _, customer := range []string{"with-pin", "orphan", "teen-principal"} {
		if _, err := tx.Exec(ctx, `INSERT INTO parental_pins(customer_ref,pin_hash) VALUES($1,'adaptive-hash')`, customer); err != nil {
			t.Fatal(err)
		}
	}
	source, err := os.ReadFile("../../../../migrations/000031_adult_profile_pins.sql")
	if err != nil {
		t.Fatal(err)
	}
	up := strings.Split(string(source), "-- +goose Down")[0]
	for _, pair := range [][2]string{{"CREATE TABLE IF NOT EXISTS adult_profile_pins", ");"}, {"INSERT INTO adult_profile_pins", ";"}, {"DO $$", "END $$;"}} {
		start := strings.Index(up, pair[0])
		if start < 0 {
			t.Fatalf("missing %s", pair[0])
		}
		end := strings.Index(up[start:], pair[1])
		if end < 0 {
			t.Fatalf("missing terminator for %s", pair[0])
		}
		if _, err := tx.Exec(ctx, up[start:start+end+len(pair[1])]); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM adult_profile_pins`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("migrated hashes=%d, want principal only", count)
	}
	var migratedID, hash string
	if err := tx.QueryRow(ctx, `SELECT profile_id::text,pin_hash FROM adult_profile_pins`).Scan(&migratedID, &hash); err != nil {
		t.Fatal(err)
	}
	if migratedID != principal || hash != "adaptive-hash" {
		t.Fatalf("migration selected %s with hash %q", migratedID, hash)
	}
	state := adultPINState{tx}
	if err := state.UpsertAdultPINHash(ctx, secondary, "secondary-hash"); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT pin_hash FROM parental_pins WHERE customer_ref='with-pin'`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash != "adaptive-hash" {
		t.Fatalf("secondary changed legacy account PIN: %q", hash)
	}
	if err := state.UpsertAdultPINHash(ctx, principal, "changed-hash"); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT pin_hash FROM parental_pins WHERE customer_ref='with-pin'`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash != "changed-hash" {
		t.Fatalf("principal rollback hash is stale: %q", hash)
	}
	insertStart := strings.Index(up, "INSERT INTO adult_profile_pins")
	insertEnd := strings.Index(up[insertStart:], ";")
	if _, err := tx.Exec(ctx, up[insertStart:insertStart+insertEnd+1]); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT pin_hash FROM adult_profile_pins WHERE profile_id=$1`, principal).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash != "changed-hash" {
		t.Fatalf("reapply overwrote changed PIN hash: %q", hash)
	}
	// Simulate an older backend changing the legacy PIN during rollback.
	if _, err := tx.Exec(ctx, `UPDATE parental_pins SET pin_hash='rollback-hash' WHERE customer_ref='with-pin'`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, up[insertStart:insertStart+insertEnd+1]); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT pin_hash FROM adult_profile_pins WHERE profile_id=$1`, principal).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash != "rollback-hash" {
		t.Fatalf("reapply missed legacy rollback change: %q", hash)
	}
	if err := tx.QueryRow(ctx, `SELECT pin_hash FROM adult_profile_pins WHERE profile_id=$1`, secondary).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash != "secondary-hash" {
		t.Fatalf("reapply overwrote secondary PIN hash: %q", hash)
	}
	down := strings.Split(string(source), "-- +goose Down")[1]
	if !strings.Contains(down, "SELECT 1;") || strings.Contains(down, "DROP TABLE") {
		t.Fatal("rollback must preserve profile PINs")
	}
	if _, err := tx.Exec(ctx, `SELECT 1`); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM parental_pins`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("rollback changed legacy hashes: %d", count)
	}
}
