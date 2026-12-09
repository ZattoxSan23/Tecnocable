package customer

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	authapplication "tecnocable-go/backend/internal/auth/application"
)

// PHPSyncHandler receives the billing system's current service entitlement.
// Account credentials and the base two-screen allowance remain local.
type PHPSyncHandler struct {
	DB       *pgxpool.Pool
	Secret   []byte
	Approver interface {
		ApproveVerified(context.Context, string, string) error
	}
}

type serviceUpdate struct {
	CustomerRef           string     `json:"customer_ref"`
	DNI                   string     `json:"dni"`
	Username              string     `json:"username"`
	DisplayName           string     `json:"display_name"`
	Status                string     `json:"status"`
	ExpiresAt             time.Time  `json:"expires_at"`
	ExtraScreens          int        `json:"extra_screens"`
	ExtraScreensExpiresAt *time.Time `json:"extra_screens_expires_at"`
	Revision              int64      `json:"revision"`
	PasswordHash          string     `json:"password_hash,omitempty"`
}

// Imported hashes are bounded to prevent expensive, attacker-controlled login work.
var phpBcryptPattern = regexp.MustCompile(`^\$2[aby]\$(10|11|12)\$[./A-Za-z0-9]{53}$`)

func validPHPHash(hash string) bool {
	if !phpBcryptPattern.MatchString(hash) {
		return false
	}
	_, err := bcrypt.Cost([]byte(hash))
	return err == nil
}

// Batch uses the same transaction and revision rules as the individual endpoint.
// Each item commits independently; callers retry failed items with the same revision.
func (h PHPSyncHandler) Batch(w http.ResponseWriter, r *http.Request) {
	body, ok := h.signedBody(w, r, 256<<10)
	if !ok {
		return
	}
	var input struct {
		Customers []json.RawMessage `json:"customers"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || len(input.Customers) == 0 || len(input.Customers) > 100 {
		http.Error(w, "customers must contain 1 to 100 items", http.StatusBadRequest)
		return
	}
	type result struct {
		Index       int    `json:"index"`
		CustomerRef string `json:"customer_ref,omitempty"`
		Status      int    `json:"status"`
		Applied     bool   `json:"applied"`
		Error       string `json:"error,omitempty"`
	}
	results := make([]result, 0, len(input.Customers))
	for i, raw := range input.Customers {
		var update serviceUpdate
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if d.Decode(&update) != nil || !validServiceUpdate(update) {
			results = append(results, result{Index: i, Status: 400, Error: "invalid service update"})
			continue
		}
		outcome := h.applyServiceUpdate(r.Context(), update)
		item := result{Index: i, CustomerRef: update.CustomerRef, Status: outcome.Status, Applied: outcome.Status == 200}
		if outcome.Status >= 400 {
			item.Error = outcome.Error
		}
		results = append(results, item)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
}

func (h PHPSyncHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, ok := h.signedBody(w, r, 16<<10)
	if !ok {
		return
	}
	var update serviceUpdate
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&update) != nil || decoder.Decode(new(any)) != io.EOF || !validServiceUpdate(update) {
		http.Error(w, "invalid service update", http.StatusBadRequest)
		return
	}
	result := h.applyServiceUpdate(r.Context(), update)
	if result.Status >= 400 {
		http.Error(w, result.Error, result.Status)
		return
	}
	if result.Status == 204 {
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"applied": true})
}

func (h PHPSyncHandler) signedBody(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, bool) {
	if len(h.Secret) < 32 {
		http.Error(w, "integration unavailable", http.StatusServiceUnavailable)
		return nil, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return nil, false
	}
	signature := strings.TrimPrefix(r.Header.Get("X-Tecnocable-Signature"), "sha256=")
	provided, err := hex.DecodeString(signature)
	if err != nil || len(provided) != sha256.Size {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return nil, false
	}
	mac := hmac.New(sha256.New, h.Secret)
	_, _ = mac.Write(body)
	if !hmac.Equal(provided, mac.Sum(nil)) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return nil, false
	}
	return body, true
}

type syncOutcome struct {
	Status int
	Error  string
}

func (h PHPSyncHandler) applyServiceUpdate(ctx context.Context, update serviceUpdate) syncOutcome {
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
	}
	defer tx.Rollback(ctx)
	// Serialize deactivation and synchronization for the same service reference.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, update.CustomerRef); err != nil {
		return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
	}
	var deactivated bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM go_account_deactivations WHERE customer_ref=$1)`, update.CustomerRef).Scan(&deactivated); err != nil {
		return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
	}
	if deactivated {
		return syncOutcome{Status: http.StatusGone, Error: "GO account deactivated"}
	}
	var storedDNI string
	var managedByPHP bool
	err = tx.QueryRow(ctx, `SELECT dni,managed_by_php FROM local_customers
		WHERE customer_ref=$1 FOR UPDATE`, update.CustomerRef).Scan(&storedDNI, &managedByPHP)
	newCustomer := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !newCustomer {
		return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
	}
	if !newCustomer && (!managedByPHP || (update.DNI != "" && storedDNI != update.DNI)) {
		return syncOutcome{Status: http.StatusConflict, Error: "customer identity conflict"}
	}
	name := strings.TrimSpace(update.DisplayName)
	if newCustomer && (len(name) < 2 || len(name) > 80) {
		return syncOutcome{Status: http.StatusBadRequest, Error: "display_name required for new customer"}
	}
	if newCustomer {
		if strings.HasPrefix(update.CustomerRef, "local-customer-") {
			return syncOutcome{Status: http.StatusConflict, Error: "reserved customer reference"}
		}
		if update.DNI == "" || update.Username == "" {
			return syncOutcome{Status: 400, Error: "dni and username required for new customer"}
		}
		if update.PasswordHash == "" {
			return syncOutcome{Status: http.StatusBadRequest, Error: "password_hash required for new customer"}
		}
		_, err = tx.Exec(ctx, `INSERT INTO local_customers(dni,username,customer_ref,display_name,password_hash,managed_by_php)
			VALUES($1,$2,$3,$4,$5,TRUE)`, update.DNI, update.Username, update.CustomerRef, name, update.PasswordHash)
		if err != nil {
			var conflict *pgconn.PgError
			if errors.As(err, &conflict) && conflict.Code == "23505" {
				return syncOutcome{Status: 409, Error: "customer identity conflict"}
			} else {
				return syncOutcome{Status: 503, Error: "storage unavailable"}
			}
		}
	}
	var revision int64
	// PHP owns service activation. Historical expiry values are ignored for its accounts.
	err = tx.QueryRow(ctx, `INSERT INTO customer_service_state
		(customer_ref,status,expires_at,extra_screens,extra_screens_expires_at,revision)
		VALUES($1,$2,$3,$4,$5,$6)
		ON CONFLICT(customer_ref) DO UPDATE SET
		status=EXCLUDED.status,expires_at=EXCLUDED.expires_at,
		extra_screens=EXCLUDED.extra_screens,extra_screens_expires_at=EXCLUDED.extra_screens_expires_at,
		revision=EXCLUDED.revision,updated_at=now()
		WHERE customer_service_state.revision < EXCLUDED.revision
		RETURNING revision`, update.CustomerRef, update.Status, nil,
		update.ExtraScreens, update.ExtraScreensExpiresAt, update.Revision).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return syncOutcome{Status: 204}
	}
	if err != nil {
		return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
	}
	if !newCustomer && update.PasswordHash != "" {
		changed, err := tx.Exec(ctx, `UPDATE local_customers SET password_hash=$2, credential_version=credential_version+1
			WHERE customer_ref=$1 AND password_hash<>$2`, update.CustomerRef, update.PasswordHash)
		if err != nil {
			return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
		}
		if changed.RowsAffected() > 0 {
			if _, err = tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=now() WHERE customer_ref=$1 AND revoked_at IS NULL`, update.CustomerRef); err != nil {
				return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
			}
		}
	}
	if !newCustomer && name != "" {
		if len(name) < 2 || len(name) > 80 {
			return syncOutcome{Status: http.StatusBadRequest, Error: "invalid display_name"}
		}
		if _, err = tx.Exec(ctx, `UPDATE local_customers SET display_name=$2 WHERE customer_ref=$1`, update.CustomerRef, name); err != nil {
			return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
		}
	}
	if !newCustomer && update.Username != "" {
		_, err = tx.Exec(ctx, `UPDATE local_customers SET username=$2 WHERE customer_ref=$1`, update.CustomerRef, update.Username)
		if err != nil {
			var conflict *pgconn.PgError
			if errors.As(err, &conflict) && conflict.Code == "23505" {
				return syncOutcome{Status: 409, Error: "username conflict"}
			}
			return syncOutcome{Status: 503, Error: "storage unavailable"}
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO profiles(customer_ref,name,profile_type,is_principal)
		VALUES($1,'Principal','ADULT',TRUE) ON CONFLICT DO NOTHING`, update.CustomerRef); err != nil {
		return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO customer_service_sync_audit(customer_ref,revision,status,extra_screens)
		VALUES($1,$2,$3,$4)`, update.CustomerRef, revision, update.Status, update.ExtraScreens); err != nil {
		return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
	}
	if err = tx.Commit(ctx); err != nil {
		return syncOutcome{Status: http.StatusServiceUnavailable, Error: "storage unavailable"}
	}
	return syncOutcome{Status: 200}
}

// ApproveDevice lets the PHP login portal authorize a TV pairing code after
// authenticating the subscriber. No customer password crosses into this API.
func (h PHPSyncHandler) ApproveDevice(w http.ResponseWriter, r *http.Request) {
	body, ok := h.signedBody(w, r, 1024)
	if !ok {
		return
	}
	var input struct {
		CustomerRef string `json:"customer_ref"`
		UserCode    string `json:"user_code"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF ||
		strings.TrimSpace(input.CustomerRef) == "" || len(input.UserCode) != 9 || input.UserCode[4] != '-' || h.Approver == nil {
		http.Error(w, "invalid device approval", http.StatusBadRequest)
		return
	}
	if err := h.Approver.ApproveVerified(r.Context(), input.UserCode, input.CustomerRef); err != nil {
		if errors.Is(err, authapplication.ErrCustomerInactive) {
			http.Error(w, "customer inactive", http.StatusForbidden)
		} else {
			http.Error(w, "device code unavailable", http.StatusConflict)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validServiceUpdate(u serviceUpdate) bool {
	if strings.TrimSpace(u.CustomerRef) == "" || len(u.CustomerRef) > 128 || strings.TrimSpace(u.CustomerRef) != u.CustomerRef || u.Revision < 1 || (u.DNI != "" && len(u.DNI) != 8) || (u.Username != "" && (len(u.Username) > 128 || strings.TrimSpace(u.Username) != u.Username)) {
		return false
	}
	if u.PasswordHash != "" && !validPHPHash(u.PasswordHash) {
		return false
	}
	if u.DisplayName != "" && (len(strings.TrimSpace(u.DisplayName)) < 2 || len(strings.TrimSpace(u.DisplayName)) > 80) {
		return false
	}
	for _, digit := range u.DNI {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	if u.Status != "ACTIVE" && u.Status != "SUSPENDED" && u.Status != "CANCELLED" {
		return false
	}
	return u.ExtraScreens >= 0 && u.ExtraScreens <= 20 &&
		(u.ExtraScreens == 0 || u.ExtraScreensExpiresAt != nil)
}
