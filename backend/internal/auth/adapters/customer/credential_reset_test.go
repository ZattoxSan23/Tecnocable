package customer

import (
	"context"
	"crypto/rand"
	"errors"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	authpostgres "tecnocable-go/backend/internal/auth/adapters/postgres"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
	"tecnocable-go/backend/internal/auth/application"
)

// Pause issuance/rotation after authentication, before the transaction takes its locks.
type gatedRepository struct {
	authpostgres.Repository
	ready   chan struct{}
	release chan struct{}
	save    bool
}

func (r gatedRepository) Save(ctx context.Context, record application.RefreshTokenRecord) error {
	if r.save {
		close(r.ready)
		select {
		case <-r.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return r.Repository.Save(ctx, record)
}
func (r gatedRepository) Rotate(ctx context.Context, old []byte, now time.Time, next application.RefreshTokenRecord) error {
	if !r.save {
		close(r.ready)
		select {
		case <-r.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return r.Repository.Rotate(ctx, old, now, next)
}

func TestCredentialResetInvalidatesSessionsAndRaces(t *testing.T) {
	pool := syncTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	h := PHPSyncHandler{DB: pool}
	a, _ := bcrypt.GenerateFromPassword([]byte("Password-A"), 10)
	b, _ := bcrypt.GenerateFromPassword([]byte("Password-B"), 10)
	u := serviceUpdate{CustomerRef: "reset-test", DNI: "99009902", Username: "99009902-01", DisplayName: "Reset test", Status: "ACTIVE", ExpiresAt: time.Now().Add(time.Hour), Revision: 1, PasswordHash: string(a)}
	apply := func(want int) {
		t.Helper()
		if result := h.applyServiceUpdate(ctx, u); result.Status != want {
			t.Fatalf("sync: %+v", result)
		}
	}
	apply(200)
	provider := NewSyncedProvider(pool)
	repo := authpostgres.NewRepository(pool)
	tokens := authtoken.NewService([]byte("a sufficiently long test signing secret"), time.Minute, time.Hour, repo, time.Now, rand.Reader, provider)
	first, err := tokens.IssueAuthenticated(ctx, u.CustomerRef, 0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := tokens.IssueAuthenticated(ctx, u.CustomerRef, 0)
	if err != nil {
		t.Fatal(err)
	}
	u.Revision = 2
	apply(200) // identical hash must not sign out clients
	if _, err = tokens.VerifySession(first.AccessToken); err != nil {
		t.Fatal(err)
	}
	rotated, err := tokens.Refresh(ctx, first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	u.Revision = 3
	u.PasswordHash = string(b)
	apply(200)
	for _, session := range []application.IssuedTokens{first, rotated, second} {
		if _, err = tokens.VerifySession(session.AccessToken); err == nil {
			t.Fatal("old access token accepted")
		}
		if _, err = tokens.Refresh(ctx, session.RefreshToken); err == nil {
			t.Fatal("old refresh token accepted")
		}
	}
	if _, err = tokens.IssueAuthenticated(ctx, u.CustomerRef, 0); !errors.Is(err, application.ErrInvalidCredentials) {
		t.Fatalf("stale authentication: %v", err)
	}
	fresh, err := tokens.IssueAuthenticated(ctx, u.CustomerRef, 1)
	if err != nil {
		t.Fatal(err)
	}
	u.Revision = 2
	u.PasswordHash = string(a)
	apply(204)
	if _, err = tokens.VerifySession(fresh.AccessToken); err != nil {
		t.Fatal("old revision revoked current session", err)
	}
	if _, err = provider.Authenticate(ctx, u.DNI, "Password-B"); err != nil {
		t.Fatal("old revision restored password", err)
	}

	for _, save := range []bool{true, false} {
		current, err := provider.FindByRef(ctx, u.CustomerRef)
		if err != nil {
			t.Fatal(err)
		}
		prior, err := tokens.IssueAuthenticated(ctx, u.CustomerRef, current.CredentialVersion)
		if err != nil {
			t.Fatal(err)
		}
		gate := gatedRepository{Repository: repo, ready: make(chan struct{}), release: make(chan struct{}), save: save}
		racing := authtoken.NewService([]byte("a sufficiently long test signing secret"), time.Minute, time.Hour, gate, time.Now, rand.Reader, provider)
		result := make(chan error, 1)
		go func() {
			var err error
			if save {
				_, err = racing.IssueAuthenticated(ctx, u.CustomerRef, current.CredentialVersion)
			} else {
				_, err = racing.Refresh(ctx, prior.RefreshToken)
			}
			result <- err
		}()
		select {
		case <-gate.ready:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		u.Revision += 2
		if save {
			u.PasswordHash = string(a)
		} else {
			u.PasswordHash = string(b)
		}
		apply(200)
		close(gate.release)
		if err = <-result; err == nil {
			t.Fatalf("reset raced with issuance save=%v", save)
		}
	}

	// Concurrent, out-of-order updates must retain the highest revision's password.
	low, high := u, u
	low.Revision = 20
	low.PasswordHash = string(a)
	high.Revision = 21
	high.PasswordHash = string(b)
	var wg sync.WaitGroup
	for _, update := range []serviceUpdate{low, high} {
		wg.Add(1)
		go func(v serviceUpdate) {
			defer wg.Done()
			r := h.applyServiceUpdate(ctx, v)
			if r.Status != 200 && r.Status != 204 {
				t.Errorf("concurrent sync: %+v", r)
			}
		}(update)
	}
	wg.Wait()
	if _, err = provider.Authenticate(ctx, u.DNI, "Password-B"); err != nil {
		t.Fatal("highest revision lost", err)
	}
	if _, err = provider.Authenticate(ctx, u.DNI, "Password-A"); err == nil {
		t.Fatal("older password restored")
	}

	// A revocation failure must roll back the password AND revision.
	before, err := provider.FindByRef(ctx, u.CustomerRef)
	if err != nil {
		t.Fatal(err)
	}
	surviving, err := tokens.IssueAuthenticated(ctx, u.CustomerRef, before.CredentialVersion)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `CREATE FUNCTION reject_revoke() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'test revocation failure'; END $$;
 CREATE TRIGGER reject_revoke BEFORE UPDATE ON refresh_tokens FOR EACH ROW EXECUTE FUNCTION reject_revoke();`)
	if err != nil {
		t.Fatal(err)
	}
	u.Revision = 22
	u.PasswordHash = string(a)
	apply(503)
	after, err := provider.FindByRef(ctx, u.CustomerRef)
	if err != nil || after.CredentialVersion != before.CredentialVersion {
		t.Fatal("failed reset changed version", err)
	}
	if _, err = tokens.VerifySession(surviving.AccessToken); err != nil {
		t.Fatal("failed reset revoked session", err)
	}
	if _, err = provider.Authenticate(ctx, u.DNI, "Password-B"); err != nil {
		t.Fatal("failed reset changed password", err)
	}
	var revision int64
	if err = pool.QueryRow(ctx, "SELECT revision FROM customer_service_state WHERE customer_ref=$1", u.CustomerRef).Scan(&revision); err != nil || revision != 21 {
		t.Fatal("failed reset changed revision", revision, err)
	}
}
