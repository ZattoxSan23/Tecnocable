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
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func deactivationRequest(h PHPSyncHandler, body []byte, signed bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/v1/integrations/php/go-account-deactivations", bytes.NewReader(body))
	if signed {
		mac := hmac.New(sha256.New, h.Secret)
		_, _ = mac.Write(body)
		r.Header.Set("X-Tecnocable-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	w := httptest.NewRecorder()
	h.DeactivateGOAccount(w, r)
	return w
}

func TestDeactivateGOAccountRejectsUnsignedUnconfirmedAndStale(t *testing.T) {
	h := PHPSyncHandler{Secret: bytes.Repeat([]byte("s"), 32)}
	body, _ := json.Marshal(map[string]any{"customer_ref": "svc-1", "username": "user-1", "authenticated_at": time.Now().Unix(), "confirm": true})
	if got := deactivationRequest(h, body, false).Code; got != http.StatusUnauthorized {
		t.Fatalf("unsigned request: %d", got)
	}
	if got := deactivationRequest(h, []byte(`{"customer_ref":"svc-1","username":"user-1","authenticated_at":1,"confirm":false}`), true).Code; got != http.StatusBadRequest {
		t.Fatalf("unconfirmed request: %d", got)
	}
	if got := deactivationRequest(h, []byte(`{"customer_ref":"svc-1","username":"user-1","authenticated_at":1,"confirm":true}`), true).Code; got != http.StatusUnauthorized {
		t.Fatalf("stale assertion: %d", got)
	}
}

func TestDeactivateGOAccountRetainsDataRevokesAccessAndBlocksResync(t *testing.T) {
	pool := syncTestDB(t)
	ctx := context.Background()
	h := PHPSyncHandler{DB: pool, Secret: bytes.Repeat([]byte("s"), 32)}
	password := "Private-test-password"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		t.Fatal(err)
	}
	u := serviceUpdate{CustomerRef: "svc-deactivate", DNI: "99009902", Username: "99009902-01", DisplayName: "Deactivation Test", Status: "ACTIVE", Revision: 1, PasswordHash: string(hash)}
	syncBody, _ := json.Marshal(u)
	if w := syncRequest(h, syncBody, false, true); w.Code != 200 {
		t.Fatalf("sync: %d %s", w.Code, w.Body.String())
	}
	refreshID, sessionID := uuid.New(), uuid.New()
	if _, err = pool.Exec(ctx, `INSERT INTO refresh_tokens(id,customer_ref,token_hash,expires_at,session_id)
		VALUES($1,$2,$3,$4,$5)`, refreshID, u.CustomerRef, bytes.Repeat([]byte("x"), 32), time.Now().Add(time.Hour), sessionID); err != nil {
		t.Fatal(err)
	}
	request := func(username string, erase bool) []byte {
		body, _ := json.Marshal(map[string]any{"customer_ref": u.CustomerRef, "username": username, "authenticated_at": time.Now().Unix(), "confirm": true, "request_data_erasure": erase})
		return body
	}
	if w := deactivationRequest(h, request("other-service", false), true); w.Code != 401 {
		t.Fatalf("wrong service: %d", w.Code)
	}
	if w := deactivationRequest(h, request(u.Username, false), true); w.Code != 204 {
		t.Fatalf("deactivate: %d %s", w.Code, w.Body.String())
	}
	if w := deactivationRequest(h, request(u.Username, false), true); w.Code != 204 {
		t.Fatalf("idempotent retry: %d", w.Code)
	}
	var status string
	if err = pool.QueryRow(ctx, `SELECT status FROM customer_service_state WHERE customer_ref=$1`, u.CustomerRef).Scan(&status); err != nil || status != "CANCELLED" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var customerCount, profileCount int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM local_customers WHERE customer_ref=$1`, u.CustomerRef).Scan(&customerCount); err != nil || customerCount != 1 {
		t.Fatalf("customer retained=%d err=%v", customerCount, err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM profiles WHERE customer_ref=$1`, u.CustomerRef).Scan(&profileCount); err != nil || profileCount != 1 {
		t.Fatalf("profile retained=%d err=%v", profileCount, err)
	}
	var revokedAt *time.Time
	if err = pool.QueryRow(ctx, `SELECT revoked_at FROM refresh_tokens WHERE id=$1`, refreshID).Scan(&revokedAt); err != nil || revokedAt == nil {
		t.Fatalf("refresh token not revoked: %v", err)
	}
	if w := syncRequest(h, syncBody, false, true); w.Code != http.StatusGone {
		t.Fatalf("sync reactivated deactivated account: %d", w.Code)
	}
	if w := deactivationRequest(h, request(u.Username, true), true); w.Code != http.StatusAccepted {
		t.Fatalf("erasure request: %d", w.Code)
	}
	var requestedAt *time.Time
	if err = pool.QueryRow(ctx, `SELECT erasure_requested_at FROM go_account_deactivations WHERE customer_ref=$1`, u.CustomerRef).Scan(&requestedAt); err != nil || requestedAt == nil {
		t.Fatalf("erasure request not recorded: %v", err)
	}
}
