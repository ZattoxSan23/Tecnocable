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
	"tecnocable-go/backend/internal/advertising/domain"
)

func TestActiveOrderGuardsCampaignUpdateAndArchive(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	adminDB, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer adminDB.Close()
	schema := "ad_guard_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = adminDB.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	defer adminDB.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE")
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(ctx, `CREATE TABLE ad_campaigns(id uuid primary key,name text,asset_id uuid,alt_text text,published bool,placements text[],priority int,maturity_level int,height_fraction float8,starts_at timestamptz,ends_at timestamptz,timezone text,active_days smallint[],daily_start_minute int,daily_end_minute int,display_seconds int,repeat_after_seconds int,archived_at timestamptz,updated_at timestamptz);
	CREATE TABLE ad_campaign_targets(campaign_id uuid,target_type text,target_id uuid,section text);
	CREATE TABLE ad_orders(id uuid primary key,campaign_id uuid,status text,starts_at timestamptz,ends_at timestamptz,allowed_hours timestamptz[]);
	CREATE TABLE ad_inventory_slots(hour timestamptz,slot int,order_id uuid);`)
	if err != nil {
		t.Fatal(err)
	}
	id, assetID, orderID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	start := time.Date(2026, 9, 28, 23, 0, 0, 0, time.UTC)
	_, err = db.Exec(ctx, `INSERT INTO ad_campaigns(id,name,asset_id,published,placements,display_seconds,daily_start_minute,daily_end_minute,timezone) VALUES($1,'Before',$2,true,'{PLAYBACK}',10,0,1440,'America/Lima')`, id, assetID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO ad_orders(id,campaign_id,status,starts_at,ends_at) VALUES($1,$2,'ACTIVE',$3,$4)`, orderID, id, start, start.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	campaign := domain.Campaign{Name: "After", AssetID: assetID, Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, Targets: []domain.Target{{Type: domain.TargetGlobal}}, Timezone: "America/Lima", ActiveDays: []time.Weekday{time.Tuesday}, DailyStartMinute: 18 * 60, DailyEndMinute: 19 * 60, DisplaySeconds: 10, RepeatAfterSeconds: 60}
	if _, err := repo.UpdateCampaign(ctx, id, campaign); err == nil || !strings.Contains(err.Error(), orderID) {
		t.Fatalf("schedule edit should identify blocking order: %v", err)
	}
	var name string
	if err := db.QueryRow(ctx, `SELECT name FROM ad_campaigns WHERE id=$1`, id).Scan(&name); err != nil || name != "Before" {
		t.Fatalf("rejected edit changed campaign: %q, %v", name, err)
	}
	if err := repo.ArchiveCampaign(ctx, id); err == nil || !strings.Contains(err.Error(), orderID) {
		t.Fatalf("archive should identify blocking order: %v", err)
	}
	if _, err := db.Exec(ctx, `UPDATE ad_orders SET status='PAUSED' WHERE id=$1`, orderID); err != nil {
		t.Fatal(err)
	}
	if err := repo.ArchiveCampaign(ctx, id); err == nil || !strings.Contains(err.Error(), orderID) {
		t.Fatalf("paused order should still block archive: %v", err)
	}
	if _, err := db.Exec(ctx, `UPDATE ad_orders SET status='CANCELED' WHERE id=$1`, orderID); err != nil {
		t.Fatal(err)
	}
	if err := repo.ArchiveCampaign(ctx, id); err != nil {
		t.Fatalf("canceled order should allow archive: %v", err)
	}
}

func TestCampaignEditCannotExcludeSelectedOrReservedHours(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	adminDB, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer adminDB.Close()
	schema := "ad_guard_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = adminDB.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	defer adminDB.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE")
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(ctx, `CREATE TABLE ad_campaigns(id uuid primary key,name text,asset_id uuid,alt_text text,published bool,placements text[],priority int,maturity_level int,height_fraction float8,starts_at timestamptz,ends_at timestamptz,timezone text,active_days smallint[],daily_start_minute int,daily_end_minute int,display_seconds int,repeat_after_seconds int,archived_at timestamptz,updated_at timestamptz);
	CREATE TABLE ad_campaign_targets(campaign_id uuid,target_type text,target_id uuid,section text);
	CREATE TABLE ad_orders(id uuid primary key,campaign_id uuid,status text,starts_at timestamptz,ends_at timestamptz,allowed_hours timestamptz[]);
	CREATE TABLE ad_inventory_slots(hour timestamptz,slot int,order_id uuid);`)
	if err != nil {
		t.Fatal(err)
	}
	id, assetID, orderID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	start := time.Date(2026, 9, 28, 23, 0, 0, 0, time.UTC)
	_, err = db.Exec(ctx, `INSERT INTO ad_campaigns(id,name,asset_id,published,placements,display_seconds,daily_start_minute,daily_end_minute,timezone) VALUES($1,'Before',$2,true,'{PLAYBACK}',10,0,1440,'America/Lima')`, id, assetID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO ad_orders(id,campaign_id,status,starts_at,ends_at,allowed_hours) VALUES($1,$2,'ACTIVE',$3,$4,$5)`, orderID, id, start, start.Add(2*time.Hour), []time.Time{start})
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	campaign := domain.Campaign{Name: "After", AssetID: assetID, Published: true, Placements: []domain.Placement{domain.PlacementPlayback}, Targets: []domain.Target{{Type: domain.TargetGlobal}}, Timezone: "America/Lima", DailyStartMinute: 19 * 60, DailyEndMinute: 20 * 60, DisplaySeconds: 10, RepeatAfterSeconds: 60}
	if _, err := repo.UpdateCampaign(ctx, id, campaign); err == nil {
		t.Fatal("material edit excluded the only selected sale hour")
	}
	if _, err = db.Exec(ctx, `UPDATE ad_orders SET allowed_hours=NULL WHERE id=$1`, orderID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, `INSERT INTO ad_inventory_slots(hour,slot,order_id) VALUES($1,1,$2)`, start, orderID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateCampaign(ctx, id, campaign); err == nil {
		t.Fatal("material edit excluded a reserved sale hour")
	}
}
