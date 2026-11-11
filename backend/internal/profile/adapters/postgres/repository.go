package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	authdomain "tecnocable-go/backend/internal/auth/domain"
	profileapplication "tecnocable-go/backend/internal/profile/application"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) Repository { return Repository{database: database} }

var _ profileapplication.TemplateRepository = Repository{}

func (repository Repository) ListOwned(ctx context.Context, customerRef string) ([]authdomain.Profile, error) {
	rows, err := repository.database.Query(ctx, `SELECT id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level, EXISTS(SELECT 1 FROM profile_pins pp WHERE pp.profile_id=profiles.id), EXISTS(SELECT 1 FROM adult_profile_pins ap WHERE ap.profile_id=profiles.id) FROM profiles WHERE customer_ref=$1 ORDER BY is_principal DESC, created_at`, customerRef)
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	defer rows.Close()
	profiles := make([]authdomain.Profile, 0)
	for rows.Next() {
		var profile authdomain.Profile
		if err := rows.Scan(&profile.ID, &profile.CustomerRef, &profile.Name, &profile.Type, &profile.AvatarKey, &profile.Principal, &profile.MaturityLevel, &profile.HasProfilePIN, &profile.AdultPINConfigured); err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, rows.Err()
}

func (repository Repository) GetOwned(ctx context.Context, customerRef, profileID string) (authdomain.Profile, error) {
	var profile authdomain.Profile
	err := repository.database.QueryRow(ctx, `SELECT id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level, EXISTS(SELECT 1 FROM profile_pins pp WHERE pp.profile_id=profiles.id), EXISTS(SELECT 1 FROM adult_profile_pins ap WHERE ap.profile_id=profiles.id) FROM profiles WHERE id=$1 AND customer_ref=$2`, profileID, customerRef).Scan(&profile.ID, &profile.CustomerRef, &profile.Name, &profile.Type, &profile.AvatarKey, &profile.Principal, &profile.MaturityLevel, &profile.HasProfilePIN, &profile.AdultPINConfigured)
	if errors.Is(err, pgx.ErrNoRows) {
		return authdomain.Profile{}, profileapplication.ErrProfileNotFound
	}
	if err != nil {
		return authdomain.Profile{}, fmt.Errorf("get owned profile: %w", err)
	}
	return profile, nil
}

func (repository Repository) CreateOwnedIfBelowLimit(ctx context.Context, customerRef string, maximum int, command profileapplication.Command) (authdomain.Profile, bool, error) {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return authdomain.Profile{}, false, fmt.Errorf("begin profile create: %w", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, customerRef); err != nil {
		return authdomain.Profile{}, false, fmt.Errorf("lock customer profiles: %w", err)
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM profiles WHERE customer_ref=$1`, customerRef).Scan(&count); err != nil {
		return authdomain.Profile{}, false, fmt.Errorf("count customer profiles: %w", err)
	}
	if count == 0 && command.Type != authdomain.ProfileAdult {
		return authdomain.Profile{}, false, profileapplication.ErrValidation
	}
	if command.BootstrapOnly && count != 0 {
		return authdomain.Profile{}, false, profileapplication.ErrManagementAuthorizationRequired
	}
	if count >= maximum {
		if err := tx.Commit(ctx); err != nil {
			return authdomain.Profile{}, false, fmt.Errorf("commit profile limit: %w", err)
		}
		return authdomain.Profile{}, false, nil
	}
	profile, err := scanProfile(tx.QueryRow(ctx, `INSERT INTO profiles (customer_ref, name, profile_type, avatar_key, is_principal, maturity_level) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level`, customerRef, command.Name, command.Type, command.AvatarKey, count == 0, command.MaturityLevel))
	if err != nil {
		return authdomain.Profile{}, false, fmt.Errorf("insert profile: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return authdomain.Profile{}, false, fmt.Errorf("commit profile create: %w", err)
	}
	return profile, true, nil
}

func (repository Repository) UpdateOwned(ctx context.Context, customerRef, profileID string, command profileapplication.UpdateCommand) (authdomain.Profile, error) {
	var profile authdomain.Profile
	err := repository.database.QueryRow(ctx, `UPDATE profiles SET name=$3, avatar_key=$4, maturity_level=CASE WHEN $5 THEN $6 ELSE maturity_level END, updated_at=now() WHERE id=$1 AND customer_ref=$2 RETURNING id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level, EXISTS(SELECT 1 FROM profile_pins pp WHERE pp.profile_id=profiles.id), EXISTS(SELECT 1 FROM adult_profile_pins ap WHERE ap.profile_id=profiles.id)`, profileID, customerRef, command.Name, command.AvatarKey, command.MaturityLevelSet, command.MaturityLevel).Scan(&profile.ID, &profile.CustomerRef, &profile.Name, &profile.Type, &profile.AvatarKey, &profile.Principal, &profile.MaturityLevel, &profile.HasProfilePIN, &profile.AdultPINConfigured)
	if errors.Is(err, pgx.ErrNoRows) {
		return authdomain.Profile{}, profileapplication.ErrProfileNotFound
	}
	if err != nil {
		return authdomain.Profile{}, fmt.Errorf("update profile: %w", err)
	}
	return profile, nil
}

func (repository Repository) WithPINLock(ctx context.Context, customerRef string, operation func(profileapplication.PINState) error) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin parental PIN transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, customerRef); err != nil {
		return fmt.Errorf("lock parental PIN: %w", err)
	}
	if err := operation(pinState{transaction: tx}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit parental PIN transaction: %w", err)
	}
	return nil
}

func (repository Repository) GetSettings(ctx context.Context, customerRef string) (profiledomain.ParentalSettings, error) {
	if _, err := repository.database.Exec(ctx, `INSERT INTO parental_settings(customer_ref) VALUES ($1) ON CONFLICT (customer_ref) DO NOTHING`, customerRef); err != nil {
		return profiledomain.ParentalSettings{}, fmt.Errorf("create parental settings: %w", err)
	}
	var settings profiledomain.ParentalSettings
	err := repository.database.QueryRow(ctx, `SELECT s.customer_ref, EXISTS(SELECT 1 FROM adult_profile_pins ap JOIN profiles p ON p.id=ap.profile_id WHERE p.customer_ref=s.customer_ref AND p.profile_type='ADULT'), s.adult_content_enabled, s.lock_adult_profile FROM parental_settings s WHERE s.customer_ref=$1`, customerRef).Scan(&settings.CustomerRef, &settings.PINConfigured, &settings.AdultContentEnabled, &settings.LockAdultProfile)
	if err != nil {
		return profiledomain.ParentalSettings{}, fmt.Errorf("get parental settings: %w", err)
	}
	return settings, nil
}

func (repository Repository) UpdateSettings(ctx context.Context, settings profiledomain.ParentalSettings) error {
	_, err := repository.database.Exec(ctx, `UPDATE parental_settings SET adult_content_enabled=$2, lock_adult_profile=$3, updated_at=now() WHERE customer_ref=$1`, settings.CustomerRef, settings.AdultContentEnabled, settings.LockAdultProfile)
	if err != nil {
		return fmt.Errorf("update parental settings: %w", err)
	}
	return nil
}

func (repository Repository) ListEnabledTemplates(ctx context.Context) ([]profiledomain.ProfileTemplate, error) {
	return repository.listTemplates(ctx, `SELECT id::text, slug, name, profile_type, maturity_level, avatar_key, display_order, enabled FROM profile_templates WHERE enabled=true ORDER BY display_order, name`)
}

func (repository Repository) GetEnabled(ctx context.Context, id string) (profiledomain.ProfileTemplate, error) {
	template, err := scanProfileTemplate(repository.database.QueryRow(ctx, `SELECT id::text, slug, name, profile_type, maturity_level, avatar_key, display_order, enabled FROM profile_templates WHERE id=$1 AND enabled=true`, id))
	if err != nil {
		return profiledomain.ProfileTemplate{}, fmt.Errorf("get enabled profile template: %w", err)
	}
	return template, nil
}

func (repository Repository) ListTemplates(ctx context.Context) ([]profiledomain.ProfileTemplate, error) {
	return repository.listTemplates(ctx, `SELECT id::text, slug, name, profile_type, maturity_level, avatar_key, display_order, enabled FROM profile_templates ORDER BY display_order, name`)
}

func (repository Repository) SaveTemplate(ctx context.Context, template profiledomain.ProfileTemplate) (profiledomain.ProfileTemplate, error) {
	return scanProfileTemplate(repository.database.QueryRow(ctx, `INSERT INTO profile_templates(slug, name, profile_type, maturity_level, avatar_key, display_order, enabled) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id::text, slug, name, profile_type, maturity_level, avatar_key, display_order, enabled`, template.Slug, template.Name, template.Type, template.MaturityLevel, template.AvatarKey, template.DisplayOrder, template.Enabled))
}

func (repository Repository) UpdateTemplate(ctx context.Context, template profiledomain.ProfileTemplate) (profiledomain.ProfileTemplate, error) {
	return scanProfileTemplate(repository.database.QueryRow(ctx, `UPDATE profile_templates SET slug=$2, name=$3, profile_type=$4, maturity_level=$5, avatar_key=$6, display_order=$7, enabled=$8, updated_at=now() WHERE id=$1 RETURNING id::text, slug, name, profile_type, maturity_level, avatar_key, display_order, enabled`, template.ID, template.Slug, template.Name, template.Type, template.MaturityLevel, template.AvatarKey, template.DisplayOrder, template.Enabled))
}

func (repository Repository) listTemplates(ctx context.Context, query string) ([]profiledomain.ProfileTemplate, error) {
	rows, err := repository.database.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list profile templates: %w", err)
	}
	defer rows.Close()
	templates := make([]profiledomain.ProfileTemplate, 0)
	for rows.Next() {
		template, err := scanProfileTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return templates, nil
}

type pinState struct{ transaction pgx.Tx }
type profilePINState struct{ transaction pgx.Tx }
type adultPINState struct{ transaction pgx.Tx }

func (repository Repository) WithAdultPINLock(ctx context.Context, profileID string, operation func(profileapplication.AdultPINState) error) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "adult-pin:"+profileID); err != nil {
		return err
	}
	if err = operation(adultPINState{tx}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (state adultPINState) GetAdultPINHash(ctx context.Context, profileID string) (string, error) {
	var hash string
	err := state.transaction.QueryRow(ctx, `SELECT pin_hash FROM adult_profile_pins WHERE profile_id=$1`, profileID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return hash, err
}
func (state adultPINState) UpsertAdultPINHash(ctx context.Context, profileID, hash string) error {
	_, err := state.transaction.Exec(ctx, `INSERT INTO adult_profile_pins(profile_id,pin_hash) VALUES($1,$2) ON CONFLICT(profile_id) DO UPDATE SET pin_hash=EXCLUDED.pin_hash,updated_at=now()`, profileID, hash)
	if err != nil {
		return err
	}
	// Keep the principal's legacy hash current for a backend rollback. Secondary
	// ADULT hashes never enter the account-wide table.
	_, err = state.transaction.Exec(ctx, `INSERT INTO parental_pins(customer_ref,pin_hash)
		SELECT p.customer_ref,$2 FROM profiles p WHERE p.id=$1 AND p.is_principal AND p.profile_type='ADULT'
		ON CONFLICT(customer_ref) DO UPDATE SET pin_hash=EXCLUDED.pin_hash,updated_at=now()`, profileID, hash)
	return err
}

func (repository Repository) WithProfilePINLock(ctx context.Context, profileID string, operation func(profileapplication.ProfilePINState) error) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, profileID); err != nil {
		return err
	}
	if err = operation(profilePINState{tx}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (state profilePINState) GetProfilePINHash(ctx context.Context, profileID string) (string, error) {
	var hash string
	err := state.transaction.QueryRow(ctx, `SELECT pin_hash FROM profile_pins WHERE profile_id=$1`, profileID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return hash, err
}
func (state profilePINState) UpsertProfilePINHash(ctx context.Context, profileID, hash string) error {
	_, err := state.transaction.Exec(ctx, `INSERT INTO profile_pins(profile_id,pin_hash) VALUES($1,$2) ON CONFLICT(profile_id) DO UPDATE SET pin_hash=EXCLUDED.pin_hash,updated_at=now()`, profileID, hash)
	return err
}
func (state profilePINState) DeleteProfilePINHash(ctx context.Context, profileID string) error {
	_, err := state.transaction.Exec(ctx, `DELETE FROM profile_pins WHERE profile_id=$1`, profileID)
	return err
}

func (state pinState) GetPINHash(ctx context.Context, customerRef string) (string, error) {
	var hash string
	err := state.transaction.QueryRow(ctx, `SELECT pin_hash FROM parental_pins WHERE customer_ref=$1`, customerRef).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get parental PIN hash: %w", err)
	}
	return hash, nil
}

func (state pinState) UpsertPINHash(ctx context.Context, customerRef, hash string) error {
	_, err := state.transaction.Exec(ctx, `INSERT INTO parental_pins (customer_ref, pin_hash) VALUES ($1, $2) ON CONFLICT (customer_ref) DO UPDATE SET pin_hash=EXCLUDED.pin_hash, updated_at=now()`, customerRef, hash)
	if err != nil {
		return fmt.Errorf("upsert parental PIN hash: %w", err)
	}
	return nil
}

type rowScanner interface{ Scan(...any) error }

func scanProfile(row rowScanner) (authdomain.Profile, error) {
	var profile authdomain.Profile
	err := row.Scan(&profile.ID, &profile.CustomerRef, &profile.Name, &profile.Type, &profile.AvatarKey, &profile.Principal, &profile.MaturityLevel)
	return profile, err
}

func scanProfileTemplate(row rowScanner) (profiledomain.ProfileTemplate, error) {
	var id, slug, name, avatar string
	var kind profiledomain.ProfileType
	var maturity profiledomain.MaturityLevel
	var order int
	var enabled bool
	if err := row.Scan(&id, &slug, &name, &kind, &maturity, &avatar, &order, &enabled); err != nil {
		return profiledomain.ProfileTemplate{}, err
	}
	template, err := profiledomain.NewProfileTemplate(id, slug, name, kind, maturity, avatar, order, enabled)
	if err != nil {
		return profiledomain.ProfileTemplate{}, fmt.Errorf("invalid stored profile template: %w", err)
	}
	return template, nil
}
