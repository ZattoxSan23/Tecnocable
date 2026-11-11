package postgres

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/playback/adapters/source"
	"testing"
	"time"
)

func vodDatabase(t *testing.T) Repository {
	t.Helper()
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	schema := "vod_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = root.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); root.Close() })
	config, _ := pgxpool.ParseConfig(raw)
	config.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	_, err = db.Exec(ctx, `CREATE TABLE playback_sources(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),source_type text NOT NULL,source_url_encrypted bytea NOT NULL,source_host text,active boolean DEFAULT true,validation_status text DEFAULT 'PENDING',priority int DEFAULT 0,validation_http_status int,validation_latency_ms bigint,last_validated_at timestamptz,updated_at timestamptz DEFAULT now());CREATE TABLE movies(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),playback_source_id uuid,published boolean DEFAULT false,updated_at timestamptz DEFAULT now());CREATE TABLE episodes(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),playback_source_id uuid,published boolean DEFAULT false)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"000011_media_processing_jobs.sql", "000039_vod_preparation.sql"} {
		data, err := os.ReadFile("../../../../migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(ctx, strings.Split(string(data), "-- +goose Down")[0]); err != nil {
			t.Fatal(err)
		}
	}
	return NewRepository(db, source.NewCipher("test-only"))
}
func TestVODReplacementPreservesPublishedAndRejectsStaleResult(t *testing.T) {
	r := vodDatabase(t)
	ctx := context.Background()
	encrypted, _ := r.cipher.Encrypt("https://cdn.test/old.mp4")
	var sourceID, movieID string
	if err := r.database.QueryRow(ctx, `INSERT INTO playback_sources(source_type,source_url_encrypted,validation_status,playback_format,preparation_status) VALUES('MP4',$1,'VALID','MP4','READY') RETURNING id::text`, encrypted).Scan(&sourceID); err != nil {
		t.Fatal(err)
	}
	if err := r.database.QueryRow(ctx, `INSERT INTO movies(playback_source_id,published) VALUES($1,true) RETURNING id::text`, sourceID).Scan(&movieID); err != nil {
		t.Fatal(err)
	}
	replacement := application.PlaybackSource{ID: sourceID, URL: "https://cdn.test/new.avi", Type: "AVI", Enabled: true}
	if err := r.ReplacePlaybackSource(ctx, "MOVIE", movieID, replacement); err != nil {
		t.Fatal(err)
	}
	if _, err := r.QueueVODPreparation(ctx, "MOVIE", movieID); err != nil {
		t.Fatal(err)
	}
	job, err := r.ClaimVODPreparation(ctx, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var published bool
	var original []byte
	if err = r.database.QueryRow(ctx, `SELECT m.published,p.source_url_encrypted FROM movies m JOIN playback_sources p ON p.id=m.playback_source_id WHERE m.id=$1`, movieID).Scan(&published, &original); err != nil {
		t.Fatal(err)
	}
	raw, _ := r.cipher.Decrypt(original)
	if !published || raw != "https://cdn.test/old.mp4" {
		t.Fatal("replacement removed published original")
	}
	replacement.URL = "https://cdn.test/newer.webm"
	replacement.Type = "WEBM"
	if err = r.ReplacePlaybackSource(ctx, "MOVIE", movieID, replacement); err != nil {
		t.Fatal(err)
	}
	accepted, err := r.FinishVODPreparation(ctx, job, application.PreparedVOD{InputFormat: "AVI", PlaybackFormat: "MP4"}, "vod/stale.mp4")
	if err != nil || accepted {
		t.Fatalf("stale accepted=%v err=%v", accepted, err)
	}
	if _, err = r.QueueVODPreparation(ctx, "MOVIE", movieID); err != nil {
		t.Fatal(err)
	}
	job, err = r.ClaimVODPreparation(ctx, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = r.FailVODPreparation(ctx, job, "MEDIA_PROBE_FAILED"); err != nil {
		t.Fatal(err)
	}
	var status string
	if err = r.database.QueryRow(ctx, `SELECT validation_status FROM playback_sources WHERE id=$1`, sourceID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "VALID" {
		t.Fatal("failed replacement invalidated original")
	}
	if _, err = r.QueueVODPreparation(ctx, "MOVIE", movieID); err != nil {
		t.Fatal(err)
	}
	job, err = r.ClaimVODPreparation(ctx, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	accepted, err = r.FinishVODPreparation(ctx, job, application.PreparedVOD{InputFormat: "WEBM", PlaybackFormat: "MP4"}, "vod/ready.mp4")
	if err != nil || !accepted {
		t.Fatalf("current accepted=%v err=%v", accepted, err)
	}
	jobs, err := r.ListMediaProcessing(ctx, "MOVIE", movieID)
	if err != nil || len(jobs) != 1 || jobs[0].PreparationStatus != "READY" {
		t.Fatalf("jobs=%+v error=%v", jobs, err)
	}
}

func TestVODExhaustedLeaseBecomesFailed(t *testing.T) {
	r := vodDatabase(t)
	ctx := context.Background()
	encrypted, _ := r.cipher.Encrypt("https://cdn.test/movie.avi")
	var sourceID, entityID string
	if err := r.database.QueryRow(ctx, `INSERT INTO playback_sources(source_type,source_url_encrypted) VALUES('AVI',$1) RETURNING id::text`, encrypted).Scan(&sourceID); err != nil {
		t.Fatal(err)
	}
	if err := r.database.QueryRow(ctx, `INSERT INTO movies(playback_source_id) VALUES($1) RETURNING id::text`, sourceID).Scan(&entityID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.QueueVODPreparation(ctx, "MOVIE", entityID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ClaimVODPreparation(ctx, time.Minute); err != nil {
		t.Fatal(err)
	}
	_, err := r.database.Exec(ctx, `UPDATE media_processing_jobs SET attempts=3,vod_lease_expires_at=now()-interval '1 second' WHERE vod_source_id=$1`, sourceID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.ClaimVODPreparation(ctx, time.Minute); err != nil {
		t.Fatal(err)
	}
	var status string
	if err = r.database.QueryRow(ctx, `SELECT preparation_status FROM playback_sources WHERE id=$1`, sourceID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "FAILED" {
		t.Fatalf("exhausted lease stays %s", status)
	}
}

func TestVODDownRefusesPreparedAndPendingSources(t *testing.T) {
	for _, prepared := range []bool{true, false} {
		t.Run(fmt.Sprintf("prepared_%t", prepared), func(t *testing.T) {
			r := vodDatabase(t)
			ctx := context.Background()
			encrypted, _ := r.cipher.Encrypt("https://cdn.test/original.avi")
			var sourceID, entityID string
			if err := r.database.QueryRow(ctx, `INSERT INTO playback_sources(source_type,source_url_encrypted) VALUES('AVI',$1) RETURNING id::text`, encrypted).Scan(&sourceID); err != nil {
				t.Fatal(err)
			}
			if err := r.database.QueryRow(ctx, `INSERT INTO movies(playback_source_id) VALUES($1) RETURNING id::text`, sourceID).Scan(&entityID); err != nil {
				t.Fatal(err)
			}
			if _, err := r.QueueVODPreparation(ctx, "MOVIE", entityID); err != nil {
				t.Fatal(err)
			}
			if prepared {
				job, err := r.ClaimVODPreparation(ctx, time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				ok, err := r.FinishVODPreparation(ctx, job, application.PreparedVOD{InputFormat: "AVI", PlaybackFormat: "MP4"}, "vod/ready.mp4")
				if err != nil || !ok {
					t.Fatalf("prepare %v %v", ok, err)
				}
			}
			data, err := os.ReadFile("../../../../migrations/000039_vod_preparation.sql")
			if err != nil {
				t.Fatal(err)
			}
			_, err = r.database.Exec(ctx, strings.Split(string(data), "-- +goose Down")[1])
			if err == nil {
				t.Fatal("destructive rollback accepted")
			}
			var input, playback, key, status string
			if err = r.database.QueryRow(ctx, `SELECT COALESCE(input_format,''),source_type,COALESCE(prepared_object_key,''),preparation_status FROM playback_sources WHERE id=$1`, sourceID).Scan(&input, &playback, &key, &status); err != nil {
				t.Fatal(err)
			}
			if prepared && (input != "AVI" || playback != "MP4" || key != "vod/ready.mp4" || status != "READY") {
				t.Fatalf("rollback corrupted prepared row: %s %s %s %s", input, playback, key, status)
			}
		})
	}
}

func queuedVOD(t *testing.T, r Repository) (string, string) {
	t.Helper()
	ctx := context.Background()
	encrypted, _ := r.cipher.Encrypt("https://cdn.test/input.avi")
	var sourceID, entityID string
	if err := r.database.QueryRow(ctx, `INSERT INTO playback_sources(source_type,source_url_encrypted) VALUES('AVI',$1) RETURNING id::text`, encrypted).Scan(&sourceID); err != nil {
		t.Fatal(err)
	}
	if err := r.database.QueryRow(ctx, `INSERT INTO movies(playback_source_id) VALUES($1) RETURNING id::text`, sourceID).Scan(&entityID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.QueueVODPreparation(ctx, "MOVIE", entityID); err != nil {
		t.Fatal(err)
	}
	return sourceID, entityID
}
func TestVODClaimSkipsSourceLockedByQueue(t *testing.T) {
	r := vodDatabase(t)
	sourceID, entityID := queuedVOD(t, r)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	queueTx, err := r.database.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer queueTx.Rollback(context.Background())
	if _, err = queueTx.Exec(ctx, `SELECT id FROM playback_sources WHERE id=$1 FOR UPDATE`, sourceID); err != nil {
		t.Fatal(err)
	}
	// Hold the queue's first lock; a real concurrent queue call waits behind it.
	queued := make(chan error, 1)
	go func() { _, err := r.QueueVODPreparation(ctx, "MOVIE", entityID); queued <- err }()
	claimed := make(chan error, 1)
	go func() {
		job, err := r.ClaimVODPreparation(ctx, time.Minute)
		if err == nil && job.ID != "" {
			err = fmt.Errorf("claimed locked source")
		}
		claimed <- err
	}()
	select {
	case err := <-claimed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(400 * time.Millisecond):
		t.Fatal("claim locks job then waits for queue source (lock inversion)")
	}
	if err = queueTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-queued; err != nil {
		t.Fatal(err)
	}
	job, err := r.ClaimVODPreparation(ctx, time.Minute)
	if err != nil || job.ID == "" {
		t.Fatalf("queue/claim result %+v %v", job, err)
	}
}
func TestVODFinishAndExpiredReclaimCannotBothOwnJob(t *testing.T) {
	r := vodDatabase(t)
	sourceID, _ := queuedVOD(t, r)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	old, err := r.ClaimVODPreparation(ctx, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// Keep the job row busy so Finish acquires its source lock and waits for job.
	blocker, err := r.database.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback(context.Background())
	if _, err = blocker.Exec(ctx, `SELECT id FROM media_processing_jobs WHERE id=$1 FOR UPDATE`, old.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = blocker.Exec(ctx, `UPDATE media_processing_jobs SET vod_lease_expires_at=now()-interval '1 second' WHERE id=$1`, old.ID); err != nil {
		t.Fatal(err)
	}

	cfg := r.database.Config()
	cfg.MaxConns = 1
	finishPool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer finishPool.Close()
	var finishPID int
	if err = finishPool.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&finishPID); err != nil {
		t.Fatal(err)
	}
	finisher := NewRepository(finishPool, r.cipher)
	finished := make(chan error, 1)
	go func() {
		accepted, err := finisher.FinishVODPreparation(ctx, old, application.PreparedVOD{InputFormat: "AVI", PlaybackFormat: "MP4"}, "vod/old.mp4")
		if err == nil && accepted {
			err = fmt.Errorf("expired owner published")
		}
		finished <- err
	}()
	deadline := time.Now().Add(time.Second)
	for {
		var blocked bool
		if err = r.database.QueryRow(ctx, `SELECT cardinality(pg_blocking_pids($1))>0`, finishPID).Scan(&blocked); err != nil {
			t.Fatal(err)
		}
		if blocked {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Finish did not reach coordinated lock")
		}
		time.Sleep(5 * time.Millisecond)
	}
	reclaimed := make(chan error, 1)
	go func() {
		job, err := r.ClaimVODPreparation(ctx, time.Minute)
		if err == nil && job.ID != "" {
			err = fmt.Errorf("reclaimed source while Finish owns source lock")
		}
		reclaimed <- err
	}()
	select {
	case err := <-reclaimed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(400 * time.Millisecond):
		t.Fatal("reclaim waits with inverted row locks")
	}
	if err = blocker.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-finished; err != nil {
		t.Fatal(err)
	}
	current, err := r.ClaimVODPreparation(ctx, time.Minute)
	if err != nil || current.ClaimToken == old.ClaimToken {
		t.Fatalf("reclaim %+v %v", current, err)
	}
	if accepted, err := r.FinishVODPreparation(ctx, old, application.PreparedVOD{InputFormat: "AVI", PlaybackFormat: "MP4"}, "vod/stale.mp4"); err != nil || accepted {
		t.Fatalf("old owner accepted %t %v", accepted, err)
	}
	if accepted, err := r.FinishVODPreparation(ctx, current, application.PreparedVOD{InputFormat: "AVI", PlaybackFormat: "MP4"}, "vod/current.mp4"); err != nil || !accepted {
		t.Fatalf("current owner rejected %t %v", accepted, err)
	}
	var key string
	if err = r.database.QueryRow(ctx, `SELECT prepared_object_key FROM playback_sources WHERE id=$1`, sourceID).Scan(&key); err != nil || key != "vod/current.mp4" {
		t.Fatalf("published key %s %v", key, err)
	}
}
