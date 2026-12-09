package customer

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	adminpassword "tecnocable-go/backend/internal/admin/adapters/password"
	"tecnocable-go/backend/internal/auth/domain"
)

var ErrDNIAlreadyRegistered = errors.New("DNI already registered")

// LocalProvider stores development accounts without changing the commercial PHP identity contract.
type LocalProvider struct {
	pool                *pgxpool.Pool
	demo                SimulatedProvider
	requireServiceState bool
}

func NewLocalProvider(pool *pgxpool.Pool) LocalProvider {
	return LocalProvider{pool: pool, demo: NewSimulatedProvider()}
}

func NewSyncedProvider(pool *pgxpool.Pool) LocalProvider {
	return LocalProvider{pool: pool, requireServiceState: true}
}

func (provider LocalProvider) Register(ctx context.Context, dni, name, password string) (domain.CustomerSnapshot, error) {
	if _, exists := provider.demo.accounts[dni]; exists {
		return domain.CustomerSnapshot{}, ErrDNIAlreadyRegistered
	}
	hash, err := adminpassword.Hash(password)
	if err != nil {
		return domain.CustomerSnapshot{}, fmt.Errorf("hash local password: %w", err)
	}
	customerRef := "local-customer-" + dni
	tx, err := provider.pool.Begin(ctx)
	if err != nil {
		return domain.CustomerSnapshot{}, fmt.Errorf("begin local registration: %w", err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO local_customers(dni, username, customer_ref, display_name, password_hash) VALUES($1,$1,$2,$3,$4)`, dni, customerRef, strings.TrimSpace(name), hash)
	if err != nil {
		var pgerr *pgconn.PgError
		if errors.As(err, &pgerr) && pgerr.Code == "23505" {
			return domain.CustomerSnapshot{}, ErrDNIAlreadyRegistered
		}
		return domain.CustomerSnapshot{}, fmt.Errorf("register local customer: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO profiles(customer_ref, name, profile_type, is_principal) VALUES($1, 'Principal', 'ADULT', TRUE)`, customerRef); err != nil {
		return domain.CustomerSnapshot{}, fmt.Errorf("create principal profile: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.CustomerSnapshot{}, fmt.Errorf("commit local registration: %w", err)
	}
	return localSnapshot(customerRef, strings.TrimSpace(name)), nil
}

func (provider LocalProvider) Authenticate(ctx context.Context, dni, password string) (domain.CustomerSnapshot, error) {
	var count int
	if err := provider.pool.QueryRow(ctx, `SELECT count(*) FROM local_customers WHERE dni=$1`, dni).Scan(&count); err != nil {
		return domain.CustomerSnapshot{}, err
	}
	if count > 1 {
		return domain.CustomerSnapshot{}, domain.ErrInvalidCredentials
	}
	var ref, name, hash string
	var version int64
	err := provider.pool.QueryRow(ctx, `SELECT customer_ref, display_name, password_hash, credential_version FROM local_customers WHERE dni=$1`, dni).Scan(&ref, &name, &hash, &version)
	if err == nil {
		valid := false
		if validPHPHash(hash) {
			valid = len(password) <= 72 && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
		} else {
			valid = adminpassword.Verify(hash, password)
		}
		if !valid {
			return domain.CustomerSnapshot{}, domain.ErrInvalidCredentials
		}
		customer, err := provider.FindByRef(ctx, ref)
		customer.CredentialVersion = version
		return customer, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.CustomerSnapshot{}, fmt.Errorf("authenticate local customer: %w", err)
	}
	return provider.demo.Authenticate(ctx, dni, password)
}

func (provider LocalProvider) AuthenticateByUsername(ctx context.Context, username, password string) (domain.CustomerSnapshot, error) {
	var ref, hash string
	var version int64
	err := provider.pool.QueryRow(ctx, `SELECT customer_ref,password_hash,credential_version FROM local_customers WHERE username=$1`, username).Scan(&ref, &hash, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.CustomerSnapshot{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.CustomerSnapshot{}, err
	}
	valid := false
	if validPHPHash(hash) {
		valid = len(password) <= 72 && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
	} else {
		valid = adminpassword.Verify(hash, password)
	}
	if !valid {
		return domain.CustomerSnapshot{}, domain.ErrInvalidCredentials
	}
	customer, err := provider.FindByRef(ctx, ref)
	customer.CredentialVersion = version
	return customer, err
}

func (provider LocalProvider) FindByRef(ctx context.Context, ref string) (domain.CustomerSnapshot, error) {
	var name string
	var status string
	var expiresAt, extraExpiresAt *time.Time
	var extraScreens int
	var hasServiceState, managedByPHP bool
	var version int64
	err := provider.pool.QueryRow(ctx, `SELECT lc.display_name, COALESCE(s.status, 'ACTIVE'), s.expires_at,
		COALESCE(s.extra_screens, 0), s.extra_screens_expires_at, s.customer_ref IS NOT NULL, lc.credential_version, lc.managed_by_php
		FROM local_customers lc LEFT JOIN customer_service_state s ON s.customer_ref=lc.customer_ref
		WHERE lc.customer_ref=$1`, ref).Scan(&name, &status, &expiresAt, &extraScreens, &extraExpiresAt, &hasServiceState, &version, &managedByPHP)
	if err == nil {
		customer := localSnapshot(ref, name)
		customer.CredentialVersion = version
		customer.Status = domain.CustomerStatus(status)
		if provider.requireServiceState && !hasServiceState {
			customer.Status = domain.CustomerSuspended
		}
		if !managedByPHP && expiresAt != nil && !time.Now().Before(*expiresAt) {
			customer.Status = domain.CustomerExpired
		}
		if extraExpiresAt != nil && time.Now().Before(*extraExpiresAt) {
			customer.Plan.MaxConcurrentStreams += extraScreens
		}
		return customer, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.CustomerSnapshot{}, fmt.Errorf("find local customer: %w", err)
	}
	return provider.demo.FindByRef(ctx, ref)
}

func localSnapshot(ref, name string) domain.CustomerSnapshot {
	return domain.CustomerSnapshot{CustomerRef: ref, DisplayName: name, Status: domain.CustomerActive,
		Plan: domain.PlanSnapshot{Code: "local", Name: "Plan local", MaxConcurrentStreams: 2}}
}
