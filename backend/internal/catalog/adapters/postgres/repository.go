package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
)

var ErrChannelNotFound = errors.New("channel not found")

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) Repository { return Repository{database: database} }

// IsRestrictedAsset prevents public /assets from serving original channel
// artwork once a channel or its category is classified as adult. A missing
// captured channel also stays private, so deleting catalog rows cannot reopen
// its old thumbnail URL.
func (repository Repository) IsRestrictedAsset(ctx context.Context, key string) (bool, error) {
	const capturedPrefix = "thumbnails/channels/"
	if strings.HasPrefix(key, capturedPrefix) && !strings.Contains(strings.TrimPrefix(key, capturedPrefix), "/") && strings.HasSuffix(key, ".jpg") {
		channelID := strings.TrimSuffix(strings.TrimPrefix(key, capturedPrefix), ".jpg")
		if _, err := uuid.Parse(channelID); err == nil {
			var restricted bool
			err = repository.database.QueryRow(ctx, `SELECT COALESCE((SELECT c.is_adult OR cat.is_adult FROM channels c JOIN categories cat ON cat.id=c.category_id WHERE c.id=$1), TRUE)`, channelID).Scan(&restricted)
			return restricted, err
		}
	}
	var restricted bool
	suffix := "/assets/" + key
	err := repository.database.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM channels c JOIN categories cat ON cat.id=c.category_id
		WHERE (c.is_adult OR cat.is_adult) AND (
			RIGHT(COALESCE(c.artwork_url,''), length($1))=$1 OR
			RIGHT(COALESCE(c.logo_url,''), length($1))=$1
		)
	)`, suffix).Scan(&restricted)
	return restricted, err
}

func (repository Repository) ListAuthorized(ctx context.Context, query application.Query) ([]domain.Channel, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT c.id::text, c.name, c.slug, cat.id::text, cat.name, c.logo_url,c.artwork_url,c.locked_artwork_url, c.age_rating, (c.is_adult OR cat.is_adult), c.featured
		FROM channels c
		JOIN categories cat ON cat.id = c.category_id
		JOIN playback_sources ps ON ps.id = c.playback_source_id
		JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
		WHERE c.active = TRUE AND c.published = TRUE AND c.archived_at IS NULL AND cat.published = TRUE AND cat.archived_at IS NULL AND ps.active = TRUE AND ps.validation_status = 'VALID'
		  AND (c.publish_from IS NULL OR c.publish_from <= now())
		  AND (c.publish_until IS NULL OR c.publish_until > now())
		  AND GREATEST(content_maturity_level(c.age_rating, c.is_adult), CASE WHEN cat.is_adult THEN 18 ELSE 0 END) <= p.maturity_level
 AND (NOT (c.is_adult OR cat.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18))
		ORDER BY c.priority DESC, cat.display_order, c.name`, query.ProfileID, query.CustomerRef, query.AdultVisible)
	if err != nil {
		return nil, fmt.Errorf("list authorized channels: %w", err)
	}
	defer rows.Close()
	channels := make([]domain.Channel, 0)
	for rows.Next() {
		channel, err := scanChannel(rows)
		if err != nil {
			return nil, err
		}
		channels = append(channels, channel)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate channels: %w", err)
	}
	return channels, nil
}

func (repository Repository) GetAuthorized(ctx context.Context, query application.Query, channelID string) (domain.Channel, error) {
	row := repository.database.QueryRow(ctx, `
		SELECT c.id::text, c.name, c.slug, cat.id::text, cat.name, c.logo_url,c.artwork_url,c.locked_artwork_url, c.age_rating, (c.is_adult OR cat.is_adult), c.featured
		FROM channels c
		JOIN categories cat ON cat.id = c.category_id
		JOIN playback_sources ps ON ps.id = c.playback_source_id
		JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
		WHERE c.id = $4 AND c.active = TRUE AND c.published = TRUE AND c.archived_at IS NULL AND cat.published = TRUE AND cat.archived_at IS NULL AND ps.active = TRUE AND ps.validation_status = 'VALID'
		  AND (c.publish_from IS NULL OR c.publish_from <= now())
		  AND (c.publish_until IS NULL OR c.publish_until > now())
		  AND GREATEST(content_maturity_level(c.age_rating, c.is_adult), CASE WHEN cat.is_adult THEN 18 ELSE 0 END) <= p.maturity_level
	AND (NOT (c.is_adult OR cat.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18))`, query.ProfileID, query.CustomerRef, query.AdultVisible, channelID)
	channel, err := scanChannel(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Channel{}, ErrChannelNotFound
	}
	return channel, err
}

func (repository Repository) ListCategories(ctx context.Context, query application.Query) ([]domain.Category, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT c.id::text, c.name, c.is_adult
		FROM categories c JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
		WHERE c.published = TRUE AND c.archived_at IS NULL AND (CASE WHEN c.is_adult THEN 18 ELSE 0 END) <= p.maturity_level
 AND (NOT c.is_adult OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18))
		ORDER BY c.display_order, c.name`, query.ProfileID, query.CustomerRef, query.AdultVisible)
	if err != nil {
		return nil, fmt.Errorf("list authorized categories: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Category, 0)
	for rows.Next() {
		var item domain.Category
		if err := rows.Scan(&item.ID, &item.Name, &item.Adult); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type rowScanner interface{ Scan(dest ...any) error }

func scanChannel(row rowScanner) (domain.Channel, error) {
	var channel domain.Channel
	if err := row.Scan(&channel.ID, &channel.Name, &channel.Slug, &channel.Category.ID, &channel.Category.Name, &channel.LogoURL, &channel.ArtworkURL, &channel.LockedArtworkURL, &channel.AgeRating, &channel.Adult, &channel.Featured); err != nil {
		return domain.Channel{}, err
	}
	return channel, nil
}
