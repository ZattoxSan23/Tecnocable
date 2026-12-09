package customer

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func syncRequest(h PHPSyncHandler, body []byte, batch bool, signed bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	if signed {
		mac := hmac.New(sha256.New, h.Secret)
		mac.Write(body)
		r.Header.Set("X-Tecnocable-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	w := httptest.NewRecorder()
	if batch {
		h.Batch(w, r)
	} else {
		h.ServeHTTP(w, r)
	}
	return w
}

func TestSyncRejectsInvalidRequestsBeforeStorage(t *testing.T) {
	h := PHPSyncHandler{Secret: bytes.Repeat([]byte("s"), 32)}
	for _, tc := range []struct {
		body          string
		batch, signed bool
		want          int
	}{
		{`{}`, false, false, 401},
		{`{"unknown":true}`, false, true, 400},
		{`{} {}`, false, true, 400},
		{`{"customers":[]}`, true, true, 400},
		{`{"customers":[{}],"unknown":true}`, true, true, 400},
		{strings.Repeat(" ", 256*1024+1), true, true, 400},
	} {
		if w := syncRequest(h, []byte(tc.body), tc.batch, tc.signed); w.Code != tc.want {
			t.Fatalf("got %d want %d", w.Code, tc.want)
		}
	}
	body, _ := json.Marshal(map[string]any{"customers": make([]any, 101)})
	if w := syncRequest(h, body, true, true); w.Code != 400 {
		t.Fatal(w.Code)
	}
}

func TestPHPHashCompatibility(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("Test-only-Password"), 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"$2a$", "$2b$", "$2y$"} {
		value := prefix + string(hash)[4:]
		if !validPHPHash(value) || bcrypt.CompareHashAndPassword([]byte(value), []byte("Test-only-Password")) != nil {
			t.Fatal("PHP bcrypt compatibility", prefix)
		}
	}
	for _, bad := range []string{"plaintext", "$2y$14$" + string(hash)[7:], "$argon2id$", string(hash)[:59]} {
		if validPHPHash(bad) {
			t.Fatal("accepted invalid hash")
		}
	}
}

func syncTestDB(t *testing.T) *pgxpool.Pool {
	return syncTestDBSeed(t, nil)
}

func syncTestDBSeed(t *testing.T, beforeUsernameMigration func(*pgxpool.Pool)) *pgxpool.Pool {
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
	schema := "php_sync_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		root.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, err := root.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE")
		if err != nil {
			t.Error(err)
		}
		root.Close()
	})
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	core, err := os.ReadFile("../../../../migrations/000001_core.sql")
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(string(core), "CREATE TABLE profiles (")
	end := strings.Index(string(core)[start:], "WHERE is_principal;") + len("WHERE is_principal;")
	if _, err = pool.Exec(ctx, string(core)[start:start+end]); err != nil {
		t.Fatal(err)
	}
	start = strings.Index(string(core), "CREATE TABLE refresh_tokens (")
	end = strings.Index(string(core)[start:], ";")
	if _, err = pool.Exec(ctx, string(core)[start:start+end+1]); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"000023_refresh_token_rotation.sql", "000049_refresh_session_id.sql", "000052_local_customers.sql", "000054_customer_service_state.sql", "000055_credential_version.sql", "000056_service_usernames.sql", "000057_go_account_deactivations.sql"} {
		if name == "000056_service_usernames.sql" && beforeUsernameMigration != nil {
			beforeUsernameMigration(pool)
		}
		sql, err := os.ReadFile("../../../../migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, strings.Split(string(sql), "-- +goose Down")[0]); err != nil {
			t.Fatal(err)
		}
	}
	return pool
}

func TestPHPSyncLifecycle(t *testing.T) {
	pool := syncTestDB(t)
	ctx := context.Background()
	h := PHPSyncHandler{DB: pool, Secret: bytes.Repeat([]byte("s"), 32)}
	hash, _ := bcrypt.GenerateFromPassword([]byte("Original-Password"), 10)
	phpHash := "$2y$" + string(hash)[4:]
	u := serviceUpdate{CustomerRef: "TC-test", DNI: "99009901", Username: "99009901-01", DisplayName: "Test Client", Status: "ACTIVE", ExpiresAt: time.Now().Add(time.Hour), Revision: 1, PasswordHash: phpHash}
	send := func(want int) {
		t.Helper()
		body, _ := json.Marshal(u)
		w := syncRequest(h, body, false, true)
		if w.Code != want {
			t.Fatalf("got %d want %d: %s", w.Code, want, w.Body.String())
		}
	}
	u.PasswordHash = ""
	send(400)
	u.PasswordHash = phpHash
	send(200)
	send(204)
	provider := NewSyncedProvider(pool)
	customer, err := provider.Authenticate(ctx, u.DNI, "Original-Password")
	if err != nil || customer.Plan.MaxConcurrentStreams != 2 {
		t.Fatalf("login: %+v %v", customer, err)
	}
	if _, err = provider.Authenticate(ctx, u.DNI, "wrong"); err == nil {
		t.Fatal("accepted wrong password")
	}
	var count int
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM profiles WHERE customer_ref=$1 AND is_principal", u.CustomerRef).Scan(&count); err != nil || count != 1 {
		t.Fatalf("profile count=%d err=%v", count, err)
	}
	nextHash, _ := bcrypt.GenerateFromPassword([]byte("Changed-Password"), 10)
	u.PasswordHash = string(nextHash)
	u.Status = "SUSPENDED"
	send(204)
	if _, err = provider.Authenticate(ctx, u.DNI, "Original-Password"); err != nil {
		t.Fatal("stale revision changed password")
	}
	u.Revision = 2
	send(200)
	customer, err = provider.Authenticate(ctx, u.DNI, "Changed-Password")
	if err != nil || customer.IsActive() {
		t.Fatal("suspension not applied", err)
	}
	if _, err = provider.Authenticate(ctx, u.DNI, "Original-Password"); err == nil {
		t.Fatal("old password accepted")
	}
	u.Revision = 3
	u.PasswordHash = ""
	u.Status = "ACTIVE"
	u.ExtraScreens = 1
	extraEnd := time.Now().Add(time.Minute)
	u.ExtraScreensExpiresAt = &extraEnd
	send(200)
	customer, err = provider.Authenticate(ctx, u.DNI, "Changed-Password")
	if err != nil || customer.Plan.MaxConcurrentStreams != 3 {
		t.Fatal("extra screen or password preservation failed", err)
	}
	u.Revision = 4
	past := time.Now().Add(-time.Minute)
	u.ExtraScreensExpiresAt = &past
	send(200)
	customer, _ = provider.FindByRef(ctx, u.CustomerRef)
	if customer.Plan.MaxConcurrentStreams != 2 {
		t.Fatal("expired extra screen retained")
	}
	u.Revision = 5
	u.ExpiresAt = past
	send(200)
	customer, _ = provider.FindByRef(ctx, u.CustomerRef)
	if !customer.IsActive() {
		t.Fatal("PHP-managed service was blocked by historical expiry")
	}
	u.CustomerRef = "conflict"
	u.PasswordHash = phpHash
	send(409)
	u.CustomerRef = "TC-test"
	u.Revision = 6
	u.PasswordHash = ""
	u.ExpiresAt = time.Now().Add(time.Hour)
	bad := u
	bad.CustomerRef = "TC-other"
	bad.Username = u.Username
	bad.DNI = u.DNI
	bad.PasswordHash = phpHash
	body, _ := json.Marshal(map[string]any{"customers": []any{u, bad, map[string]any{"unknown": true}}})
	w := syncRequest(h, body, true, true)
	var result struct {
		Results []struct {
			Status int `json:"status"`
		}
	}
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != 200 || len(result.Results) != 3 {
		t.Fatal(w.Body.String())
	}
	for i, want := range []int{200, 409, 400} {
		if result.Results[i].Status != want {
			t.Fatalf("batch item %d: %d", i, result.Results[i].Status)
		}
	}
	send(204)
}
