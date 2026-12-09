package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/auth/application"
	"tecnocable-go/backend/internal/auth/domain"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return Repository{pool: pool}
}

func (repository Repository) ListOwned(ctx context.Context, customerRef string) ([]domain.Profile, error) {
	rows, err := repository.pool.Query(ctx, `SELECT id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level, EXISTS(SELECT 1 FROM profile_pins pp WHERE pp.profile_id=profiles.id), EXISTS(SELECT 1 FROM adult_profile_pins ap WHERE ap.profile_id=profiles.id) FROM profiles WHERE customer_ref=$1 AND enabled=TRUE ORDER BY is_principal DESC, display_order, created_at`, customerRef)
	if err != nil {
		return nil, fmt.Errorf("list customer profiles: %w", err)
	}
	defer rows.Close()
	profiles := make([]domain.Profile, 0)
	for rows.Next() {
		profile, err := scanProfileWithPIN(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, rows.Err()
}

func (repository Repository) EnsurePrincipal(ctx context.Context, customer domain.CustomerSnapshot) (domain.Profile, error) {
	transaction, err := repository.pool.Begin(ctx)
	if err != nil {
		return domain.Profile{}, fmt.Errorf("begin profile transaction: %w", err)
	}
	defer transaction.Rollback(ctx)
	if _, err := transaction.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", customer.CustomerRef); err != nil {
		return domain.Profile{}, fmt.Errorf("lock customer profiles: %w", err)
	}

	profile, err := scanProfileWithPIN(transaction.QueryRow(ctx, `
		SELECT id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level, EXISTS(SELECT 1 FROM profile_pins pp WHERE pp.profile_id=profiles.id), EXISTS(SELECT 1 FROM adult_profile_pins ap WHERE ap.profile_id=profiles.id)
		FROM profiles WHERE customer_ref = $1 AND is_principal = TRUE`, customer.CustomerRef))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return domain.Profile{}, fmt.Errorf("find principal profile: %w", err)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		profile, err = scanProfile(transaction.QueryRow(ctx, `
			INSERT INTO profiles(customer_ref, name, profile_type, is_principal)
			VALUES ($1, 'Principal', 'ADULT', TRUE)
			RETURNING id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level`, customer.CustomerRef))
		if err != nil {
			return domain.Profile{}, fmt.Errorf("create principal profile: %w", err)
		}
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.Profile{}, fmt.Errorf("commit principal profile: %w", err)
	}
	return profile, nil
}

func (repository Repository) Save(ctx context.Context, token application.RefreshTokenRecord) error {
	tx, err := repository.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = lockCredentialVersion(ctx, tx, token.CustomerRef, token.CredentialVersion); err != nil {
		return err
	}
	sessionID := token.SessionID
	if sessionID == "" {
		sessionID = token.ID
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO refresh_tokens(id, session_id, customer_ref, token_hash, expires_at, credential_version)
		VALUES ($1, $2, $3, $4, $5, $6)`, token.ID, sessionID, token.CustomerRef, token.TokenHash, token.ExpiresAt, token.CredentialVersion)
	if err != nil {
		return fmt.Errorf("insert refresh token: %w", err)
	}
	return tx.Commit(ctx)
}

// Always lock the customer before refresh rows, matching the reset transaction.
func lockCredentialVersion(ctx context.Context, tx pgx.Tx, ref string, expected int64) error {
	var current int64
	err := tx.QueryRow(ctx, `SELECT credential_version FROM local_customers WHERE customer_ref=$1 FOR SHARE`, ref).Scan(&current)
	// Development fixtures have no local customer row and always use version zero.
	if errors.Is(err, pgx.ErrNoRows) && expected == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	if current != expected {
		return application.ErrInvalidRefreshToken
	}
	return nil
}

func (repository Repository) Consume(ctx context.Context, tokenHash []byte, now time.Time) (string, error) {
	customerRef, _, err := repository.ConsumeSession(ctx, tokenHash, now)
	return customerRef, err
}

func (repository Repository) InspectSession(ctx context.Context, tokenHash []byte, now time.Time) (string, string, error) {
	var customerRef, sessionID string
	err := repository.pool.QueryRow(ctx, `
		SELECT customer_ref, session_id FROM refresh_tokens
		WHERE token_hash = $1 AND used_at IS NULL AND revoked_at IS NULL AND expires_at > $2`, tokenHash, now).Scan(&customerRef, &sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", application.ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", fmt.Errorf("inspect refresh token: %w", err)
	}
	return customerRef, sessionID, nil
}

func (repository Repository) ConsumeSession(ctx context.Context, tokenHash []byte, now time.Time) (string, string, error) {
	var customerRef, sessionID string
	err := repository.pool.QueryRow(ctx, `
		UPDATE refresh_tokens SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL AND revoked_at IS NULL AND expires_at > $2
		RETURNING customer_ref, session_id`, tokenHash, now).Scan(&customerRef, &sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", application.ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", fmt.Errorf("consume refresh token: %w", err)
	}
	return customerRef, sessionID, nil
}

func (repository Repository) Rotate(ctx context.Context, oldTokenHash []byte, now time.Time, next application.RefreshTokenRecord) error {
	tx, err := repository.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin refresh rotation: %w", err)
	}
	defer tx.Rollback(ctx)
	if err = lockCredentialVersion(ctx, tx, next.CustomerRef, next.CredentialVersion); err != nil {
		return err
	}

	var customerRef, sessionID string
	err = tx.QueryRow(ctx, `
		UPDATE refresh_tokens SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL AND revoked_at IS NULL AND expires_at > $2 AND credential_version=$3
		RETURNING customer_ref, session_id`, oldTokenHash, now, next.CredentialVersion).Scan(&customerRef, &sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrInvalidRefreshToken
	}
	if err != nil {
		return fmt.Errorf("consume refresh token during rotation: %w", err)
	}
	if customerRef != next.CustomerRef || sessionID != next.SessionID {
		return application.ErrInvalidRefreshToken
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO refresh_tokens(id, session_id, customer_ref, token_hash, expires_at, credential_version)
		VALUES ($1, $2, $3, $4, $5, $6)`, next.ID, next.SessionID, next.CustomerRef, next.TokenHash, next.ExpiresAt, next.CredentialVersion); err != nil {
		return fmt.Errorf("insert rotated refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit refresh rotation: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProfile(row rowScanner) (domain.Profile, error) {
	var profile domain.Profile
	var profileType string
	err := row.Scan(&profile.ID, &profile.CustomerRef, &profile.Name, &profileType, &profile.AvatarKey, &profile.Principal, &profile.MaturityLevel)
	profile.Type = domain.ProfileType(profileType)
	return profile, err
}

func scanProfileWithPIN(row rowScanner) (domain.Profile, error) {
	var profile domain.Profile
	var profileType string
	err := row.Scan(&profile.ID, &profile.CustomerRef, &profile.Name, &profileType, &profile.AvatarKey, &profile.Principal, &profile.MaturityLevel, &profile.HasProfilePIN, &profile.AdultPINConfigured)
	profile.Type = domain.ProfileType(profileType)
	return profile, err
}
