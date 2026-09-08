package postgres

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/auth/domain"
)

type Repository struct{ database *pgxpool.Pool }
func NewRepository(database *pgxpool.Pool) Repository { return Repository{database: database} }
func (repository Repository) ListOwned(ctx context.Context, customerRef string) ([]domain.Profile, error) {
	rows, err := repository.database.Query(ctx, `SELECT id::text, customer_ref, name, profile_type, avatar_key, is_principal FROM profiles WHERE customer_ref=$1 ORDER BY is_principal DESC, created_at`, customerRef)
	if err != nil { return nil, fmt.Errorf("list profiles: %w", err) }
	defer rows.Close()
	profiles := make([]domain.Profile, 0)
	for rows.Next() {
		var profile domain.Profile
		if err := rows.Scan(&profile.ID, &profile.CustomerRef, &profile.Name, &profile.Type, &profile.AvatarKey, &profile.Principal); err != nil { return nil, err }
		profiles = append(profiles, profile)
	}
	return profiles, rows.Err()
}
