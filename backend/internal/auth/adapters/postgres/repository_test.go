package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/auth/application"
)

// TEST_DATABASE_URL points to a disposable development DB; each test uses its own schema.
func refreshRepository(t *testing.T) Repository {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required for PostgreSQL integration")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "refresh_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = pool.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
		pool.Close()
	})
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	testPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(testPool.Close)
	core, err := os.ReadFile("../../../../migrations/000001_core.sql")
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(string(core), "CREATE TABLE refresh_tokens (")
	end := strings.Index(string(core)[start:], ";")
	if _, err = testPool.Exec(ctx, string(core)[start:start+end+1]); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"000023_refresh_token_rotation.sql", "000049_refresh_session_id.sql", "000052_local_customers.sql", "000055_credential_version.sql"} {
		migration, err := os.ReadFile("../../../../migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		up := strings.Split(string(migration), "-- +goose Down")[0]
		if _, err = testPool.Exec(ctx, up); err != nil {
			t.Fatal(err)
		}
	}
	return NewRepository(testPool)
}

func TestConsumeAtomicallyAllowsOneConcurrentRequest(t *testing.T) {
	repository := refreshRepository(t)
	ctx := context.Background()
	now := time.Now().UTC()
	hash := sha256.Sum256([]byte("concurrent-refresh-token"))
	if err := repository.Save(ctx, application.RefreshTokenRecord{ID: uuid.NewString(), CustomerRef: "customer-1", TokenHash: hash[:], ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 8)
	var wg sync.WaitGroup
	for i := 0; i < cap(results); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ref, err := repository.Consume(ctx, hash[:], now)
			if err == nil && ref != "customer-1" {
				err = errors.New("wrong customer identity")
			}
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	winners := 0
	for err := range results {
		if err == nil {
			winners++
		} else if !errors.Is(err, application.ErrInvalidRefreshToken) {
			t.Error(err)
		}
	}
	if winners != 1 {
		t.Fatalf("successful consumes=%d, want 1", winners)
	}
}

func TestConsumeRejectsExpiredRevokedAndUnknown(t *testing.T) {
	repository := refreshRepository(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	for _, scenario := range []string{"expired", "revoked", "unknown"} {
		t.Run(scenario, func(t *testing.T) {
			hash := sha256.Sum256([]byte(scenario))
			if scenario != "unknown" {
				expires := now.Add(time.Hour)
				if scenario == "expired" {
					expires = now
				}
				if err := repository.Save(ctx, application.RefreshTokenRecord{ID: uuid.NewString(), CustomerRef: "customer-1", TokenHash: hash[:], ExpiresAt: expires}); err != nil {
					t.Fatal(err)
				}
				if scenario == "revoked" {
					if _, err := repository.pool.Exec(ctx, "UPDATE refresh_tokens SET revoked_at=$1 WHERE token_hash=$2", now, hash[:]); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, err := repository.Consume(ctx, hash[:], now); !errors.Is(err, application.ErrInvalidRefreshToken) {
				t.Fatalf("Consume() error=%v", err)
			}
		})
	}
}
