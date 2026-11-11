package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/playback/adapters/source"
	"testing"
)

func ratingDatabase(t *testing.T) Repository {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "rating_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); root.Close() })
	cfg, _ := pgxpool.ParseConfig(dsn)
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	for _, table := range []string{"movies", "series", "playback_sources"} {
		if _, err = db.Exec(ctx, "CREATE TABLE "+table+" (LIKE public."+table+" INCLUDING DEFAULTS)"); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"movies", "series"} {
		if _, err = db.Exec(ctx, "ALTER TABLE "+table+" DROP COLUMN IF EXISTS rating_conflict"); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile("../../../../migrations/000042_rating_policy_and_conflicts.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, strings.Split(string(data), "-- +goose Down")[0]); err != nil {
		t.Fatal(err)
	}
	return NewRepository(db, source.NewCipher("test-only"))
}
func TestRatingPolicyVersionCASAndConflictLifecycle(t *testing.T) {
	r := ratingDatabase(t)
	ctx := context.Background()
	policy, err := r.ActiveRatingPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	oldVersion := policy.Version
	policy.PreviousVersion = oldVersion
	policy.Version = "test-v2"
	policy.Reason = "Reviewed numeric equivalence"
	policy.CreatedBy = "editor-1"
	for i := range policy.Rules {
		if policy.Rules[i].Country == "GB" && policy.Rules[i].RawRating == "15" {
			policy.Rules[i].Level = "18+"
		}
	}
	saved, err := r.SaveRatingPolicy(ctx, policy)
	if err != nil {
		t.Fatal(err)
	}
	if saved.CreatedBy != "editor-1" || saved.CreatedAt.IsZero() {
		t.Fatal("missing audit")
	}
	stale := policy
	stale.Version = "test-v3"
	if _, err = r.SaveRatingPolicy(ctx, stale); !errors.Is(err, application.ErrRatingPolicyChanged) {
		t.Fatalf("stale update: %v", err)
	}
	policy, err = r.ActiveRatingPolicy(ctx)
	if err != nil || policy.Version != "test-v2" {
		t.Fatalf("active=%+v err=%v", policy, err)
	}
	for _, kind := range []string{"movie", "series"} {
		t.Run(kind, func(t *testing.T) {
			table := ratingTable(kind)
			system := "TMDB_RELEASE_DATES"
			if kind == "series" {
				system = "TMDB_CONTENT_RATINGS"
			}
			candidates := policy.Map([]application.RatingCandidate{{Provider: "TMDB", Country: "GB", System: system, MediaType: kind, RawRating: "15", Edition: "2020"}})
			decision, err := application.ConfirmRatingCandidate(candidates, candidates[0], "18+", "Reviewed edition", "editor-1")
			if err != nil {
				t.Fatal(err)
			}
			evidence, _ := json.Marshal(decision)
			var id string
			if err = r.database.QueryRow(ctx, `INSERT INTO `+table+`(title,slug,metadata_provider,metadata_provider_id,age_rating,age_rating_source,rating_review,published) VALUES('Same title',$1,'TMDB','42','18+','EDITORIAL_VERIFIED',$2,true) RETURNING id::text`, kind, evidence).Scan(&id); err != nil {
				t.Fatal(err)
			}
			if err = r.RecordRatingConflicts(ctx, kind, "TMDB", "42", candidates); err != nil {
				t.Fatal(err)
			}
			conflict, err := r.HasRatingConflict(ctx, kind, id)
			if err != nil || conflict {
				t.Fatalf("unchanged evidence conflict=%v err=%v", conflict, err)
			}
			candidates = append(candidates, application.RatingCandidate{Provider: "TMDB", Country: "PE", System: system, MediaType: kind, RawRating: "13+", SuggestedLevel: "13+", MappingVersion: policy.Version})
			if err = r.RecordRatingConflicts(ctx, kind, "TMDB", "42", candidates); err != nil {
				t.Fatal(err)
			}
			conflict, err = r.HasRatingConflict(ctx, kind, id)
			if err != nil || !conflict {
				t.Fatalf("missing conflict: %v", err)
			}
			var age string
			var published bool
			if err = r.database.QueryRow(ctx, "SELECT age_rating,published FROM "+table+" WHERE id=$1", id).Scan(&age, &published); err != nil || age != "18+" || !published {
				t.Fatalf("decision changed: %s/%v %v", age, published, err)
			}
			decision.EvidenceFingerprint = application.RatingEvidenceFingerprint(candidates)
			if kind == "movie" {
				_, err = r.UpdateMovie(ctx, id, application.UpdateMovieCommand{AgeRating: &age, RatingDecision: &decision})
			} else {
				_, err = r.UpdateSeries(ctx, id, application.UpdateSeriesCommand{AgeRating: &age, RatingDecision: &decision})
			}
			if err != nil {
				t.Fatal(err)
			}
			conflict, err = r.HasRatingConflict(ctx, kind, id)
			if err != nil || conflict {
				t.Fatalf("review did not close conflict: %v", err)
			}
			if err = r.RecordRatingConflicts(ctx, kind, "TMDB", "42", candidates); err != nil {
				t.Fatal(err)
			}
			conflict, err = r.HasRatingConflict(ctx, kind, id)
			if err != nil || conflict {
				t.Fatalf("same reviewed evidence reopened: %v", err)
			}
		})
	}
}
