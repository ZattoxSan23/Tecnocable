package customer

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// DeactivateGOAccount disables streaming access without deleting account records.
// A separate erasure request can be recorded for review. The PHP server must
// verify the user's session and service ownership before signing the assertion.
func (h PHPSyncHandler) DeactivateGOAccount(w http.ResponseWriter, r *http.Request) {
	body, ok := h.signedBody(w, r, 4<<10)
	if !ok {
		return
	}
	var input struct {
		CustomerRef     string `json:"customer_ref"`
		Username        string `json:"username"`
		AuthenticatedAt int64  `json:"authenticated_at"`
		Confirm         bool   `json:"confirm"`
		RequestErase    bool   `json:"request_data_erasure"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF ||
		!input.Confirm || input.CustomerRef == "" || len(input.CustomerRef) > 128 ||
		strings.TrimSpace(input.CustomerRef) != input.CustomerRef ||
		input.Username == "" || len(input.Username) > 128 ||
		strings.TrimSpace(input.Username) != input.Username {
		http.Error(w, "invalid deactivation request", http.StatusBadRequest)
		return
	}
	// This signed assertion must be fresh; PHP must create it only after checking
	// its authenticated session, CSRF token and ownership of customer_ref.
	now := time.Now().Unix()
	if input.AuthenticatedAt < now-300 || input.AuthenticatedAt > now+30 {
		http.Error(w, "stale authentication assertion", http.StatusUnauthorized)
		return
	}
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
		return
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, input.CustomerRef); err != nil {
		http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
		return
	}
	var managedByPHP bool
	err = tx.QueryRow(ctx, `SELECT managed_by_php FROM local_customers WHERE customer_ref=$1 AND username=$2 FOR UPDATE`, input.CustomerRef, input.Username).Scan(&managedByPHP)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
		return
	}
	if !managedByPHP {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	var alreadyDeactivated bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM go_account_deactivations WHERE customer_ref=$1)`, input.CustomerRef).Scan(&alreadyDeactivated); err != nil {
		http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
		return
	}
	if !alreadyDeactivated {
		result, updateErr := tx.Exec(ctx, `UPDATE customer_service_state SET status='CANCELLED', updated_at=now() WHERE customer_ref=$1`, input.CustomerRef)
		if updateErr != nil || result.RowsAffected() != 1 {
			http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
			return
		}
		if _, err = tx.Exec(ctx, `UPDATE local_customers SET credential_version=credential_version+1 WHERE customer_ref=$1`, input.CustomerRef); err != nil {
			http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
			return
		}
		if _, err = tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=now() WHERE customer_ref=$1 AND revoked_at IS NULL`, input.CustomerRef); err != nil {
			http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
			return
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO go_account_deactivations(customer_ref, erasure_requested_at)
		VALUES($1, CASE WHEN $2::boolean THEN now() ELSE NULL END)
		ON CONFLICT(customer_ref) DO UPDATE SET erasure_requested_at=
		COALESCE(go_account_deactivations.erasure_requested_at, EXCLUDED.erasure_requested_at)`, input.CustomerRef, input.RequestErase); err != nil {
		http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
		return
	}
	if input.RequestErase {
		w.WriteHeader(http.StatusAccepted)
	} else {
		w.WriteHeader(http.StatusNoContent)
	}
}
