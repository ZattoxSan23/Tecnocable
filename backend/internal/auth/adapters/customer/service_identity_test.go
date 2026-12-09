package customer

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"tecnocable-go/backend/internal/auth/domain"
)

func TestMultipleServicesShareDNIWithoutSharingAccess(t *testing.T) {
	db := syncTestDB(t)
	h := PHPSyncHandler{DB: db}
	ctx := context.Background()
	hash1, _ := bcrypt.GenerateFromPassword([]byte("one-secret"), 10)
	hash2, _ := bcrypt.GenerateFromPassword([]byte("two-secret"), 10)
	first := serviceUpdate{CustomerRef: "service-1", DNI: "99009977", Username: "99009977-01", DisplayName: "First service", Status: "ACTIVE", ExtraScreens: 1, Revision: 1, PasswordHash: string(hash1)}
	extra := time.Now().Add(time.Hour)
	first.ExtraScreensExpiresAt = &extra
	second := serviceUpdate{CustomerRef: "service-2", DNI: first.DNI, Username: "TC000184", DisplayName: "Second service", Status: "ACTIVE", Revision: 1, PasswordHash: string(hash2)}
	for _, u := range []serviceUpdate{first, second} {
		if result := h.applyServiceUpdate(ctx, u); result.Status != 200 {
			t.Fatal(result)
		}
	}
	provider := NewSyncedProvider(db)
	a, err := provider.AuthenticateByUsername(ctx, first.Username, "one-secret")
	if err != nil || a.CustomerRef != first.CustomerRef || a.Plan.MaxConcurrentStreams != 3 {
		t.Fatalf("first: %+v %v", a, err)
	}
	b, err := provider.AuthenticateByUsername(ctx, second.Username, "two-secret")
	if err != nil || b.CustomerRef != second.CustomerRef || b.Plan.MaxConcurrentStreams != 2 {
		t.Fatalf("second: %+v %v", b, err)
	}
	if _, err = provider.Authenticate(ctx, first.DNI, "one-secret"); err != domain.ErrInvalidCredentials {
		t.Fatal("ambiguous DNI login accepted", err)
	}
	duplicate := second
	duplicate.CustomerRef = "service-3"
	duplicate.Username = first.Username
	if result := h.applyServiceUpdate(ctx, duplicate); result.Status != 409 {
		t.Fatal("duplicate username", result)
	}
	first.Status = "SUSPENDED"
	first.Revision = 2
	first.PasswordHash = ""
	if result := h.applyServiceUpdate(ctx, first); result.Status != 200 {
		t.Fatal(result)
	}
	a, _ = provider.FindByRef(ctx, first.CustomerRef)
	b, _ = provider.FindByRef(ctx, second.CustomerRef)
	if a.IsActive() || !b.IsActive() {
		t.Fatal("service state leaked across shared DNI")
	}
	first.Status = "ACTIVE"
	first.Revision = 3
	if result := h.applyServiceUpdate(ctx, first); result.Status != 200 {
		t.Fatal(result)
	}
	first.ExtraScreensExpiresAt = new(time.Time)
	*first.ExtraScreensExpiresAt = time.Now().Add(-time.Minute)
	first.Revision = 4
	if result := h.applyServiceUpdate(ctx, first); result.Status != 200 {
		t.Fatal(result)
	}
	a, _ = provider.FindByRef(ctx, first.CustomerRef)
	if !a.IsActive() || a.Plan.MaxConcurrentStreams != 2 {
		t.Fatal("expired extra affected base service")
	}
	var audits int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM customer_service_sync_audit WHERE customer_ref=$1`, first.CustomerRef).Scan(&audits); err != nil || audits != 4 {
		t.Fatal("audit count", audits, err)
	}
}

func TestDirectAccountKeepsExpiryAndLegacyUsername(t *testing.T) {
	db := syncTestDB(t)
	ctx := context.Background()
	hash, _ := bcrypt.GenerateFromPassword([]byte("local-secret"), 10)
	_, err := db.Exec(ctx, `INSERT INTO local_customers(dni,username,customer_ref,display_name,password_hash) VALUES($1,$1,$2,$3,$4)`, "99887766", "local-customer-99887766", "Direct customer", string(hash))
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	_, err = db.Exec(ctx, `INSERT INTO customer_service_state(customer_ref,status,expires_at,revision) VALUES($1,'ACTIVE',$2,1)`, "local-customer-99887766", past)
	if err != nil {
		t.Fatal(err)
	}
	provider := NewLocalProvider(db)
	customer, err := provider.AuthenticateByUsername(ctx, "99887766", "local-secret")
	if err != nil || customer.IsActive() {
		t.Fatal("direct expiry bypassed", err)
	}
	if customer.Plan.MaxConcurrentStreams != 2 {
		t.Fatal("base screens changed")
	}
}

func TestUsernameMigrationPreservesExistingAccounts(t *testing.T) {
	ctx := context.Background()
	past := time.Now().Add(-time.Hour)
	db := syncTestDBSeed(t, func(pool *pgxpool.Pool) {
		for _, item := range []struct{ dni, ref string }{
			{"11112222", "local-customer-11112222"},
			{"33334444", "php-service-old"},
		} {
			if _, err := pool.Exec(ctx, `INSERT INTO local_customers(dni,customer_ref,display_name,password_hash) VALUES($1,$2,'Existing customer','legacy-hash')`, item.dni, item.ref); err != nil {
				t.Fatal(err)
			}
			if _, err := pool.Exec(ctx, `INSERT INTO customer_service_state(customer_ref,status,expires_at,revision) VALUES($1,'ACTIVE',$2,1)`, item.ref, past); err != nil {
				t.Fatal(err)
			}
		}
	})
	for _, item := range []struct {
		dni, ref string
		managed  bool
	}{
		{"11112222", "local-customer-11112222", false},
		{"33334444", "php-service-old", true},
	} {
		var username string
		var managed bool
		var retainedExpiry time.Time
		err := db.QueryRow(ctx, `SELECT lc.username,lc.managed_by_php,s.expires_at FROM local_customers lc JOIN customer_service_state s USING(customer_ref) WHERE lc.customer_ref=$1`, item.ref).Scan(&username, &managed, &retainedExpiry)
		if err != nil || username != item.dni || managed != item.managed || retainedExpiry.IsZero() {
			t.Fatalf("migration of %s: username=%s managed=%v err=%v", item.ref, username, managed, err)
		}
	}
	provider := NewLocalProvider(db)
	direct, err := provider.FindByRef(ctx, "local-customer-11112222")
	if err != nil || direct.IsActive() {
		t.Fatal("local expiry lost", err)
	}
	php, err := provider.FindByRef(ctx, "php-service-old")
	if err != nil || !php.IsActive() {
		t.Fatal("PHP active status lost", err)
	}
}
