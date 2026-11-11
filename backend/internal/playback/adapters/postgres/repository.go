package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/playback/domain"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) Repository { return Repository{database: database} }

func (repository Repository) GetOwned(ctx context.Context, customerRef, profileID string) (domain.Profile, error) {
	var profile domain.Profile
	err := repository.database.QueryRow(ctx, `SELECT id::text, customer_ref, profile_type, maturity_level FROM profiles WHERE id = $1 AND customer_ref = $2`, profileID, customerRef).
		Scan(&profile.ID, &profile.CustomerRef, &profile.Type, &profile.MaturityLevel)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Profile{}, domain.ErrProfileNotOwned
		}
		return domain.Profile{}, fmt.Errorf("get owned profile: %w", err)
	}
	return profile, nil
}

func (repository Repository) FindAvailable(ctx context.Context, contentType domain.ContentType, contentID string) (domain.Content, error) {
	var content domain.Content
	content.Type = contentType
	var err error
	switch contentType {
	case domain.ContentChannel:
		err = repository.database.QueryRow(ctx, `
		SELECT c.id::text, c.playback_source_id::text, (c.is_adult OR category.is_adult),
			content_maturity_level(c.age_rating, c.is_adult OR category.is_adult), COALESCE(s.video_resolution, ''), COALESCE(s.dynamic_range, '')
		FROM channels c JOIN categories category ON category.id = c.category_id
		JOIN playback_sources s ON s.id = c.playback_source_id
		WHERE c.id = $1 AND UPPER(BTRIM(c.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND c.active = TRUE AND c.published = TRUE AND s.active = TRUE
		  AND s.validation_status = 'VALID'
		  AND (c.publish_from IS NULL OR c.publish_from <= now())
		  AND (c.publish_until IS NULL OR c.publish_until > now())`, contentID).Scan(&content.ID, &content.SourceID, &content.Adult, &content.MaturityLevel, &content.VideoPresentation.Resolution, &content.VideoPresentation.DynamicRange)
	case domain.ContentMovie:
		err = repository.database.QueryRow(ctx, `
		SELECT m.id::text, m.playback_source_id::text, m.is_adult, content_maturity_level(m.age_rating, m.is_adult), COALESCE(s.video_resolution, ''), COALESCE(s.dynamic_range, '')
		FROM movies m JOIN playback_sources s ON s.id = m.playback_source_id
		WHERE m.id = $1 AND UPPER(BTRIM(m.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND m.published = TRUE AND s.active = TRUE AND s.validation_status = 'VALID'
		  AND (m.publish_from IS NULL OR m.publish_from <= now())
		  AND (m.publish_until IS NULL OR m.publish_until > now())`, contentID).Scan(&content.ID, &content.SourceID, &content.Adult, &content.MaturityLevel, &content.VideoPresentation.Resolution, &content.VideoPresentation.DynamicRange)
	case domain.ContentEpisode:
		err = repository.database.QueryRow(ctx, `
		SELECT e.id::text, e.playback_source_id::text, (e.is_adult OR s.is_adult),
			content_maturity_level(s.age_rating, e.is_adult OR s.is_adult), COALESCE(ps.video_resolution, ''), COALESCE(ps.dynamic_range, '')
		FROM episodes e JOIN seasons sn ON sn.id = e.season_id JOIN series s ON s.id = sn.series_id
		JOIN playback_sources ps ON ps.id = e.playback_source_id
		WHERE e.id = $1 AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND e.published = TRUE AND s.published = TRUE AND ps.active = TRUE AND ps.validation_status = 'VALID'
		  AND (s.publish_from IS NULL OR s.publish_from <= now())
		  AND (s.publish_until IS NULL OR s.publish_until > now())`, contentID).Scan(&content.ID, &content.SourceID, &content.Adult, &content.MaturityLevel, &content.VideoPresentation.Resolution, &content.VideoPresentation.DynamicRange)
	default:
		return domain.Content{}, pgx.ErrNoRows
	}
	if err != nil {
		return domain.Content{}, fmt.Errorf("find available content: %w", err)
	}
	if contentType == domain.ContentMovie || contentType == domain.ContentEpisode {
		var preview domain.PreviewThumbnails
		err = repository.database.QueryRow(ctx, `
			SELECT vtt_url, interval_seconds, tile_width, tile_height
			FROM content_preview_thumbnails WHERE content_type=$1 AND content_id=$2`, contentType, contentID).
			Scan(&preview.VTTURL, &preview.IntervalSeconds, &preview.TileWidth, &preview.TileHeight)
		if err == nil {
			content.Preview = &preview
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return domain.Content{}, fmt.Errorf("find preview thumbnails: %w", err)
		}
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id::text, label, COALESCE(language, ''), asset_url, mime_type, is_default, forced
		FROM content_subtitle_tracks
		WHERE content_type = $1 AND content_id = $2 AND active = TRUE
		ORDER BY display_order, label, id`, contentType, contentID)
	if err != nil {
		return domain.Content{}, fmt.Errorf("find subtitle tracks: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var subtitle domain.SubtitleTrack
		if err := rows.Scan(&subtitle.ID, &subtitle.Label, &subtitle.Language, &subtitle.URL, &subtitle.MIMEType, &subtitle.Default, &subtitle.Forced); err != nil {
			return domain.Content{}, fmt.Errorf("scan subtitle track: %w", err)
		}
		content.Subtitles = append(content.Subtitles, subtitle)
	}
	if err := rows.Err(); err != nil {
		return domain.Content{}, fmt.Errorf("iterate subtitle tracks: %w", err)
	}
	return content, nil
}

func (repository Repository) GetProgress(ctx context.Context, profileID string, contentType domain.ContentType, contentID string) (domain.Progress, error) {
	var progress domain.Progress
	err := repository.database.QueryRow(ctx, `
		SELECT profile_id::text, content_type, content_id::text, position_seconds, duration_seconds, updated_at, completed
		FROM playback_progress
		WHERE profile_id = $1 AND content_type = $2 AND content_id = $3`,
		profileID, contentType, contentID).Scan(
		&progress.ProfileID, &progress.ContentType, &progress.ContentID,
		&progress.PositionSec, &progress.DurationSec, &progress.UpdatedAt, &progress.Completed)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Progress{}, domain.ErrProgressNotFound
		}
		return domain.Progress{}, fmt.Errorf("get progress: %w", err)
	}
	return progress, nil
}

func (repository Repository) GetAuthorizedMovieDuration(ctx context.Context, customerRef, profileID, movieID string) (int64, error) {
	var durationSec int64
	err := repository.database.QueryRow(ctx, `
		SELECT COALESCE(m.duration_seconds, 0)
		FROM movies m
		JOIN playback_sources ps ON ps.id = m.playback_source_id
		JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
		WHERE m.id = $3 AND UPPER(BTRIM(m.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND m.published = TRUE AND m.archived_at IS NULL
		  AND ps.active = TRUE AND ps.validation_status = 'VALID'
		  AND (m.publish_from IS NULL OR m.publish_from <= now())
		  AND (m.publish_until IS NULL OR m.publish_until > now())
		  AND content_maturity_level(m.age_rating, m.is_adult) <= p.maturity_level`,
		profileID, customerRef, movieID).Scan(&durationSec)
	if err != nil {
		return 0, fmt.Errorf("get authorized movie duration: %w", err)
	}
	return durationSec, nil
}

func (repository Repository) GetAuthorizedMovieAdult(ctx context.Context, customerRef, profileID, movieID string) (bool, error) {
	var adult bool
	err := repository.database.QueryRow(ctx, `
		SELECT m.is_adult
		FROM movies m JOIN playback_sources ps ON ps.id = m.playback_source_id
		JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
		WHERE m.id = $3 AND m.published = TRUE AND m.archived_at IS NULL
		  AND ps.active = TRUE AND ps.validation_status = 'VALID'
		  AND (m.publish_from IS NULL OR m.publish_from <= now())
		  AND (m.publish_until IS NULL OR m.publish_until > now())
		  AND UPPER(BTRIM(m.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17')
		  AND content_maturity_level(m.age_rating, m.is_adult) <= p.maturity_level`, profileID, customerRef, movieID).Scan(&adult)
	if err != nil {
		return false, fmt.Errorf("get authorized movie adult flag: %w", err)
	}
	return adult, nil
}

func (repository Repository) GetAuthorizedEpisodeAdult(ctx context.Context, customerRef, profileID, episodeID string) (bool, error) {
	var adult bool
	err := repository.database.QueryRow(ctx, `
		SELECT (s.is_adult OR e.is_adult)
		FROM episodes e JOIN seasons sn ON sn.id = e.season_id JOIN series s ON s.id = sn.series_id
		JOIN playback_sources ps ON ps.id = e.playback_source_id
		JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
		WHERE e.id = $3 AND e.published = TRUE AND e.archived_at IS NULL
		  AND sn.archived_at IS NULL AND s.published = TRUE AND s.archived_at IS NULL
		  AND ps.active = TRUE AND ps.validation_status = 'VALID'
		  AND (s.publish_from IS NULL OR s.publish_from <= now())
		  AND (s.publish_until IS NULL OR s.publish_until > now())
		  AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17')
		  AND content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level`, profileID, customerRef, episodeID).Scan(&adult)
	if err != nil {
		return false, fmt.Errorf("get authorized episode adult flag: %w", err)
	}
	return adult, nil
}

func (repository Repository) UpsertProgress(ctx context.Context, progress domain.Progress) error {
	_, err := repository.database.Exec(ctx, upsertProgressSQL,
		progress.ProfileID, progress.ContentType, progress.ContentID,
		progress.PositionSec, progress.DurationSec, progress.UpdatedAt, progress.Completed)
	if err != nil {
		return fmt.Errorf("upsert progress: %w", err)
	}
	return nil
}

const upsertProgressSQL = `
		INSERT INTO playback_progress (profile_id, content_type, content_id, position_seconds, duration_seconds, updated_at, completed)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (profile_id, content_type, content_id) DO UPDATE SET
			position_seconds = EXCLUDED.position_seconds,
			duration_seconds = EXCLUDED.duration_seconds,
			updated_at = EXCLUDED.updated_at,
			completed = EXCLUDED.completed`

func (repository Repository) UpsertProgressAndQualifyMovieView(ctx context.Context, progress domain.Progress) error {
	transaction, err := repository.database.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin qualified movie progress: %w", err)
	}
	defer transaction.Rollback(ctx)

	if _, err := transaction.Exec(ctx, upsertProgressSQL,
		progress.ProfileID, progress.ContentType, progress.ContentID,
		progress.PositionSec, progress.DurationSec, progress.UpdatedAt, progress.Completed); err != nil {
		return fmt.Errorf("upsert qualified movie progress: %w", err)
	}

	if _, err := transaction.Exec(ctx, `
		WITH first_view AS (
			INSERT INTO movie_profile_views (profile_id, movie_id, qualified_at)
			VALUES ($1, $2, $3)
			ON CONFLICT (profile_id, movie_id) DO NOTHING
			RETURNING movie_id
		)
		INSERT INTO movie_view_stats (movie_id, qualified_view_count, last_qualified_view_at)
		SELECT movie_id, 1, $3 FROM first_view
		ON CONFLICT (movie_id) DO UPDATE SET
			qualified_view_count = movie_view_stats.qualified_view_count + 1,
			last_qualified_view_at = EXCLUDED.last_qualified_view_at`,
		progress.ProfileID, progress.ContentID, progress.UpdatedAt); err != nil {
		return fmt.Errorf("qualify movie view: %w", err)
	}
	if err := transaction.Commit(ctx); err != nil {
		return fmt.Errorf("commit qualified movie progress: %w", err)
	}
	return nil
}

func (repository Repository) ListProgressByProfile(ctx context.Context, profileID string, contentTypes ...domain.ContentType) ([]domain.Progress, error) {
	if len(contentTypes) == 0 {
		contentTypes = []domain.ContentType{domain.ContentMovie, domain.ContentEpisode}
	}
	typeClause := ""
	args := []any{profileID}
	for i, ct := range contentTypes {
		if i == 0 {
			typeClause = fmt.Sprintf("content_type = $%d", i+2)
		} else {
			typeClause = fmt.Sprintf("%s OR content_type = $%d", typeClause, i+2)
		}
		args = append(args, ct)
	}
	query := fmt.Sprintf(`
		WITH ranked_progress AS (
			SELECT p.profile_id, p.content_type, p.content_id, p.position_seconds, p.duration_seconds, p.updated_at, p.completed,
				ROW_NUMBER() OVER (
					PARTITION BY CASE WHEN p.content_type = 'EPISODE' THEN sn.series_id::text ELSE p.content_id::text END
					ORDER BY p.updated_at DESC, p.content_id DESC
				) AS series_rank
			FROM playback_progress p
			LEFT JOIN episodes e ON p.content_type = 'EPISODE' AND e.id = p.content_id
			LEFT JOIN seasons sn ON sn.id = e.season_id
			WHERE p.profile_id = $1 AND (%s)
		)
		SELECT profile_id::text, content_type, content_id::text, position_seconds, duration_seconds, updated_at, completed
		FROM ranked_progress
		WHERE content_type <> 'EPISODE' OR series_rank = 1
		ORDER BY updated_at DESC`, typeClause)
	rows, err := repository.database.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list progress: %w", err)
	}
	defer rows.Close()

	var results []domain.Progress
	for rows.Next() {
		var p domain.Progress
		if err := rows.Scan(&p.ProfileID, &p.ContentType, &p.ContentID, &p.PositionSec, &p.DurationSec, &p.UpdatedAt, &p.Completed); err != nil {
			return nil, fmt.Errorf("scan progress: %w", err)
		}
		results = append(results, p)
	}
	return results, rows.Err()
}

func IsNotFound(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
