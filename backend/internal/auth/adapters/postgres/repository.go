package postgres

import (
	"context"
	"errors"
	"fmt"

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

func (repository Repository) EnsurePrincipal(ctx context.Context, customer domain.CustomerSnapshot) (domain.Profile, error) {
	transaction, err := repository.pool.Begin(ctx)
	if err != nil {
		return domain.Profile{}, fmt.Errorf("begin profile transaction: %w", err)
	}
	defer transaction.Rollback(ctx)
	if _, err := transaction.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", customer.CustomerRef); err != nil {
		return domain.Profile{}, fmt.Errorf("lock customer profiles: %w", err)
	}

	profile, err := scanProfile(transaction.QueryRow(ctx, `
		SELECT id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level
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
	_, err := repository.pool.Exec(ctx, `
		INSERT INTO refresh_tokens(id, customer_ref, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)`, token.ID, token.CustomerRef, token.TokenHash, token.ExpiresAt)
	if err != nil {
		return fmt.Errorf("insert refresh token: %w", err)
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
