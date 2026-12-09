package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/admin/domain"
	"tecnocable-go/backend/internal/playback/adapters/source"
)

type Repository struct {
	database *pgxpool.Pool
	cipher   source.Cipher
}

func (repository Repository) ClaimDueThumbnailChannels(ctx context.Context, limit int, lease time.Duration) ([]application.ThumbnailCandidate, error) {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin thumbnail claim: %w", err)
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `
		WITH due AS (
			SELECT c.id,ps.source_url_encrypted,ps.source_type,ps.priority
			FROM channels c
			JOIN playback_sources ps ON ps.id=c.playback_source_id
			WHERE c.active=TRUE AND c.published=TRUE AND c.archived_at IS NULL
			  AND ps.active=TRUE AND ps.validation_status='VALID'
			  AND (c.thumbnail_next_retry_at IS NULL OR c.thumbnail_next_retry_at<=now())
			  AND (c.last_thumbnail_success_at IS NULL OR c.last_thumbnail_success_at + make_interval(mins=>c.thumbnail_interval_minutes)<=now())
			ORDER BY c.last_thumbnail_success_at NULLS FIRST,c.last_thumbnail_attempt_at NULLS FIRST
			FOR UPDATE OF c SKIP LOCKED
			LIMIT $1
		)
		UPDATE channels c
		SET last_thumbnail_attempt_at=now(),thumbnail_next_retry_at=now()+make_interval(secs=>$2),updated_at=now()
		FROM due
		WHERE c.id=due.id
		RETURNING c.id::text,due.source_url_encrypted,due.source_type,due.priority`, limit, int64(lease/time.Second))
	if err != nil {
		return nil, fmt.Errorf("claim due thumbnails: %w", err)
	}
	defer rows.Close()
	items := make([]application.ThumbnailCandidate, 0, limit)
	for rows.Next() {
		var item application.ThumbnailCandidate
		var encryptedURL []byte
		if err := rows.Scan(&item.ChannelID, &encryptedURL, &item.Source.Type, &item.Source.Priority); err != nil {
			return nil, fmt.Errorf("scan due thumbnail: %w", err)
		}
		item.Source.URL, err = repository.cipher.Decrypt(encryptedURL)
		if err != nil {
			return nil, err
		}
		item.Source.Enabled = true
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due thumbnails: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit thumbnail claim: %w", err)
	}
	return items, nil
}

func (repository Repository) MarkThumbnailSuccess(ctx context.Context, channelID, artworkURL string, capturedAt time.Time) error {
	_, err := repository.database.Exec(ctx, `UPDATE channels SET artwork_url=$2,locked_artwork_url=$4,last_thumbnail_success_at=$3,thumbnail_capture_failures=0,thumbnail_next_retry_at=NULL,updated_at=now() WHERE id=$1`, channelID, artworkURL, capturedAt, lockedChannelArtworkURL(channelID))
	if err != nil {
		return fmt.Errorf("mark thumbnail success: %w", err)
	}
	return nil
}

func lockedChannelArtworkURL(channelID string) string {
	return "/assets/thumbnails/channels/locked/" + channelID + ".jpg"
}

func (repository Repository) MarkThumbnailFailure(ctx context.Context, channelID string, attemptedAt time.Time, threshold int, retryDelay, backoff time.Duration) error {
	_, err := repository.database.Exec(ctx, `
		UPDATE channels
		SET last_thumbnail_attempt_at=$2,
			thumbnail_capture_failures=thumbnail_capture_failures+1,
			thumbnail_next_retry_at=$2+make_interval(secs=>CASE WHEN thumbnail_capture_failures+1 >= $3 THEN $5 ELSE $4 END),
			updated_at=now()
		WHERE id=$1`, channelID, attemptedAt, threshold, int64(retryDelay/time.Second), int64(backoff/time.Second))
	if err != nil {
		return fmt.Errorf("mark thumbnail failure: %w", err)
	}
	return nil
}

func (repository Repository) FindAdminByUsername(ctx context.Context, username string) (domain.Admin, string, error) {
	var admin domain.Admin
	var hash string
	err := repository.database.QueryRow(ctx, `
		SELECT id::text, username, role, active, password_hash
		FROM admin_users WHERE username = $1`, strings.TrimSpace(username)).
		Scan(&admin.ID, &admin.Username, &admin.Role, &admin.Active, &hash)
	if err != nil {
		return domain.Admin{}, "", fmt.Errorf("find administrator: %w", err)
	}
	return admin, hash, nil
}

func (repository Repository) FindAdminByID(ctx context.Context, id string) (domain.Admin, error) {
	var admin domain.Admin
	err := repository.database.QueryRow(ctx, `
		SELECT id::text, username, role, active
		FROM admin_users WHERE id = $1`, id).
		Scan(&admin.ID, &admin.Username, &admin.Role, &admin.Active)
	if err != nil {
		return domain.Admin{}, fmt.Errorf("find administrator by id: %w", err)
	}
	return admin, nil
}

func (repository Repository) EnsureBootstrap(ctx context.Context, username, passwordHash string, replaceExisting bool) error {
	_, err := repository.database.Exec(ctx, `
		INSERT INTO admin_users(username, password_hash, role, active)
		VALUES ($1, $2, 'SUPER_ADMIN', TRUE)
		ON CONFLICT(username) DO UPDATE SET
		password_hash=CASE WHEN $3 THEN EXCLUDED.password_hash ELSE admin_users.password_hash END,
		role=CASE WHEN $3 THEN 'SUPER_ADMIN' ELSE admin_users.role END,
		active=CASE WHEN $3 THEN TRUE ELSE admin_users.active END,
		updated_at=CASE WHEN $3 THEN now() ELSE admin_users.updated_at END`, username, passwordHash, replaceExisting)
	if err != nil {
		return fmt.Errorf("bootstrap administrator: %w", err)
	}
	return nil
}

func (repository Repository) ListAdmins(ctx context.Context) ([]domain.Admin, error) {
	rows, err := repository.database.Query(ctx, `SELECT id::text,username,role,active FROM admin_users ORDER BY username`)
	if err != nil {
		return nil, fmt.Errorf("list administrators: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Admin, 0)
	for rows.Next() {
		var item domain.Admin
		if err := rows.Scan(&item.ID, &item.Username, &item.Role, &item.Active); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (repository Repository) CreateAdmin(ctx context.Context, username, passwordHash string, role domain.Role) (domain.Admin, error) {
	item := domain.Admin{Username: username, Role: role, Active: true}
	err := repository.database.QueryRow(ctx, `INSERT INTO admin_users(username,password_hash,role,active) VALUES($1,$2,$3,TRUE) RETURNING id::text`, username, passwordHash, role).Scan(&item.ID)
	if err != nil {
		return domain.Admin{}, fmt.Errorf("create administrator: %w", err)
	}
	return item, nil
}

func (repository Repository) UpdateAdmin(ctx context.Context, id string, role *domain.Role, active *bool) (domain.Admin, error) {
	var item domain.Admin
	err := repository.database.QueryRow(ctx, `UPDATE admin_users SET role=COALESCE($2,role),active=COALESCE($3,active),updated_at=now() WHERE id=$1 RETURNING id::text,username,role,active`, id, role, active).Scan(&item.ID, &item.Username, &item.Role, &item.Active)
	if err != nil {
		return domain.Admin{}, fmt.Errorf("update administrator: %w", err)
	}
	return item, nil
}

func NewRepository(database *pgxpool.Pool, cipher source.Cipher) Repository {
	return Repository{database: database, cipher: cipher}
}

func (repository Repository) SaveMovie(ctx context.Context, movie application.Movie, playback application.PlaybackSource) (application.Movie, error) {
	if movie.Genres == nil {
		movie.Genres = []string{}
	}
	if movie.Cast == nil {
		movie.Cast = []string{}
	}
	encryptedURL, err := repository.cipher.Encrypt(playback.URL)
	if err != nil {
		return application.Movie{}, fmt.Errorf("encrypt playback source: %w", err)
	}
	parsed, err := url.Parse(playback.URL)
	if err != nil {
		return application.Movie{}, fmt.Errorf("parse playback source: %w", err)
	}
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return application.Movie{}, fmt.Errorf("begin movie transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := tx.QueryRow(ctx, `
		INSERT INTO playback_sources(source_type, source_url_encrypted, source_host, active, validation_status, priority)
		VALUES ($1, $2, $3, $4, 'PENDING', $5)
		RETURNING id::text`, playback.Type, encryptedURL, parsed.Hostname(), playback.Enabled, playback.Priority).Scan(&movie.PlaybackSourceID); err != nil {
		return application.Movie{}, fmt.Errorf("create movie source: %w", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO movies(playback_source_id, metadata_provider, metadata_provider_id, imdb_id, title, original_title, slug, synopsis, age_rating, duration_seconds, release_year,
		genres, cast_members, director, poster_url, backdrop_url, trailer_url, imdb_rating, imdb_vote_count, provider_rating, provider_vote_count,
		is_adult, published, featured, priority, age_rating_source, age_rating_country, age_rating_verified_at, rating_review, trailer_preview_url)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, ''), $5, NULLIF($6, ''), $7, $8, $9, NULLIF($10, 0) * 60, NULLIF($11, 0),
		$12, $13, NULLIF($14, ''), NULLIF($15, ''), NULLIF($16, ''), NULLIF($17, ''), $18, $19, $20, $21, $22, $23, $24, $25, $26, NULLIF($27,''), $28, $29::jsonb, NULLIF($30,''))
		RETURNING id::text`,
		movie.PlaybackSourceID, movie.MetadataProvider, movie.MetadataProviderID, movie.IMDbID, movie.Title, movie.OriginalTitle, slugify(movie.Title), movie.Description,
		defaultAgeRating(movie.AgeRating), movie.RuntimeMinutes, movie.Year, movie.Genres, movie.Cast,
		movie.Director, movie.PosterURL, movie.BackdropURL, movie.TrailerURL, movie.IMDbRating, movie.IMDbVoteCount,
		movie.ProviderRating, movie.ProviderVoteCount, movie.Adult, movie.Published, movie.Featured, movie.Priority, movie.AgeRatingSource, movie.AgeRatingCountry, movie.AgeRatingVerifiedAt, ratingReviewJSON(movie.RatingReview), movie.TrailerPreviewURL,
	).Scan(&movie.ID); err != nil {
		return application.Movie{}, fmt.Errorf("create movie: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return application.Movie{}, fmt.Errorf("commit movie: %w", err)
	}
	return movie, nil
}

func (repository Repository) ListMovies(ctx context.Context) ([]application.Movie, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT id::text, COALESCE(metadata_provider, ''), COALESCE(metadata_provider_id, ''), COALESCE(imdb_id, ''), title, COALESCE(original_title, ''), synopsis,
		COALESCE(release_year, 0), COALESCE(duration_seconds / 60, 0), age_rating, genres, cast_members,
		COALESCE(director, ''), COALESCE(poster_url, ''), COALESCE(backdrop_url, ''), COALESCE(artwork_url, ''), COALESCE(trailer_url, ''), imdb_rating, imdb_vote_count, provider_rating, provider_vote_count,
		imdb_last_synced_at, playback_source_id::text,COALESCE((SELECT validation_status FROM playback_sources ps WHERE ps.id=movies.playback_source_id),'MISSING'), is_adult, published, featured, priority, publish_from, publish_until, age_rating_source, COALESCE(age_rating_country,''), age_rating_verified_at, rating_review, COALESCE(trailer_preview_url,'')
		FROM movies WHERE archived_at IS NULL ORDER BY featured DESC, priority DESC, title`)
	if err != nil {
		return nil, fmt.Errorf("list admin movies: %w", err)
	}
	defer rows.Close()
	items := make([]application.Movie, 0)
	for rows.Next() {
		var movie application.Movie
		var review []byte
		if err := rows.Scan(&movie.ID, &movie.MetadataProvider, &movie.MetadataProviderID, &movie.IMDbID, &movie.Title, &movie.OriginalTitle, &movie.Description,
			&movie.Year, &movie.RuntimeMinutes, &movie.AgeRating, &movie.Genres, &movie.Cast, &movie.Director,
			&movie.PosterURL, &movie.BackdropURL, &movie.ArtworkURL, &movie.TrailerURL, &movie.IMDbRating, &movie.IMDbVoteCount, &movie.ProviderRating, &movie.ProviderVoteCount,
			&movie.IMDbLastSyncedAt, &movie.PlaybackSourceID, &movie.SourceStatus, &movie.Adult, &movie.Published, &movie.Featured, &movie.Priority,
			&movie.PublishFrom, &movie.PublishUntil, &movie.AgeRatingSource, &movie.AgeRatingCountry, &movie.AgeRatingVerifiedAt, &review, &movie.TrailerPreviewURL); err != nil {
			return nil, fmt.Errorf("scan admin movie: %w", err)
		}
		if len(review) > 0 {
			if err := json.Unmarshal(review, &movie.RatingReview); err != nil {
				return nil, fmt.Errorf("decode movie rating review: %w", err)
			}
		}
		items = append(items, movie)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
func (repository Repository) UpdateMovie(ctx context.Context, id string, command application.UpdateMovieCommand) (application.Movie, error) {
	var item application.Movie
	var review []byte
	err := repository.database.QueryRow(ctx, `
		UPDATE movies SET title=COALESCE($2,title),synopsis=COALESCE($3,synopsis),release_year=COALESCE($4,release_year),duration_seconds=COALESCE($5*60,duration_seconds),age_rating=COALESCE($6,age_rating),genres=COALESCE($7,genres),director=COALESCE($8,director),poster_url=COALESCE($9,poster_url),backdrop_url=COALESCE($10,backdrop_url),trailer_url=COALESCE($11,trailer_url),published=COALESCE($12,published),featured=COALESCE($13,featured),priority=COALESCE($14,priority),is_adult=COALESCE($15,is_adult),age_rating_source=CASE WHEN $16::jsonb IS NOT NULL THEN 'EDITORIAL_VERIFIED' WHEN $6::text IS NOT NULL THEN CASE WHEN UPPER(BTRIM($6)) IN ('UNRATED','') THEN 'UNVERIFIED' ELSE 'EDITORIAL' END ELSE age_rating_source END,age_rating_country=CASE WHEN $16::jsonb IS NOT NULL THEN $16::jsonb->>'country' WHEN $6::text IS NOT NULL THEN NULL ELSE age_rating_country END,age_rating_verified_at=CASE WHEN $6::text IS NOT NULL THEN CASE WHEN UPPER(BTRIM($6)) IN ('UNRATED','') THEN NULL ELSE now() END ELSE age_rating_verified_at END,rating_review=CASE WHEN $6::text IS NOT NULL THEN $16::jsonb ELSE rating_review END,rating_conflict=CASE WHEN $16::jsonb IS NOT NULL THEN NULL ELSE rating_conflict END,trailer_preview_url=CASE WHEN $17::text IS NULL THEN trailer_preview_url ELSE NULLIF($17,'') END,updated_at=now()
		WHERE id=$1 RETURNING id::text,title,synopsis,COALESCE(release_year,0),COALESCE(duration_seconds/60,0),age_rating,genres,COALESCE(director,''),COALESCE(poster_url,''),COALESCE(backdrop_url,''),COALESCE(trailer_url,''),published,featured,priority,is_adult,age_rating_source,COALESCE(age_rating_country,''),age_rating_verified_at,rating_review,COALESCE(trailer_preview_url,'')`,
		id, command.Title, command.Description, command.Year, command.RuntimeMinutes, command.AgeRating, command.Genres, command.Director, command.PosterURL, command.BackdropURL, command.TrailerURL, command.Published, command.Featured, command.Priority, command.Adult, ratingReviewJSON(command.RatingDecision), command.TrailerPreviewURL,
	).Scan(&item.ID, &item.Title, &item.Description, &item.Year, &item.RuntimeMinutes, &item.AgeRating, &item.Genres, &item.Director, &item.PosterURL, &item.BackdropURL, &item.TrailerURL, &item.Published, &item.Featured, &item.Priority, &item.Adult, &item.AgeRatingSource, &item.AgeRatingCountry, &item.AgeRatingVerifiedAt, &review, &item.TrailerPreviewURL)
	if err != nil {
		return application.Movie{}, fmt.Errorf("update movie: %w", err)
	}
	if len(review) > 0 {
		if err := json.Unmarshal(review, &item.RatingReview); err != nil {
			return application.Movie{}, err
		}
	}
	return item, nil
}

// ContentAdult resolves the inherited classification used by catalog and playback.
// Missing rows and failed lookups return errors so mutations fail closed.
func (repository Repository) ContentAdult(ctx context.Context, entityType, entityID string) (bool, error) {
	var query string
	switch entityType {
	case "CATEGORY":
		query = `SELECT is_adult FROM categories WHERE id=$1`
	case "MOVIE":
		query = `SELECT is_adult FROM movies WHERE id=$1`
	case "SERIES":
		query = `SELECT is_adult FROM series WHERE id=$1`
	case "CHANNEL":
		query = `SELECT c.is_adult OR cat.is_adult FROM channels c JOIN categories cat ON cat.id=c.category_id WHERE c.id=$1`
	case "SEASON":
		query = `SELECT s.is_adult FROM seasons se JOIN series s ON s.id=se.series_id WHERE se.id=$1`
	case "EPISODE":
		query = `SELECT e.is_adult OR s.is_adult FROM episodes e JOIN seasons se ON se.id=e.season_id JOIN series s ON s.id=se.series_id WHERE e.id=$1`
	default:
		return false, application.ErrUnsupportedContentType
	}
	var adult bool
	if err := repository.database.QueryRow(ctx, query, entityID).Scan(&adult); err != nil {
		return false, fmt.Errorf("read admin content classification: %w", err)
	}
	return adult, nil
}

func (repository Repository) SaveCategory(ctx context.Context, category application.Category) (application.Category, error) {
	err := repository.database.QueryRow(ctx, `INSERT INTO categories(slug, name, is_adult, display_order, published) VALUES ($1,$2,$3,$4,$5) RETURNING id::text`, slugify(category.Name), category.Name, category.Adult, category.Order, category.Published).Scan(&category.ID)
	if err != nil {
		return application.Category{}, fmt.Errorf("create category: %w", err)
	}
	return category, nil
}
func (repository Repository) ListCategories(ctx context.Context) ([]application.Category, error) {
	rows, err := repository.database.Query(ctx, `SELECT id::text, name, published, is_adult, display_order FROM categories WHERE archived_at IS NULL ORDER BY display_order, name`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()
	items := make([]application.Category, 0)
	for rows.Next() {
		var item application.Category
		if err := rows.Scan(&item.ID, &item.Name, &item.Published, &item.Adult, &item.Order); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (repository Repository) UpdateCategory(ctx context.Context, id string, command application.UpdateCategoryCommand) (application.Category, error) {
	var item application.Category
	err := repository.database.QueryRow(ctx, `
		UPDATE categories SET name=COALESCE($2,name), published=COALESCE($3,published),
		is_adult=COALESCE($4,is_adult), display_order=COALESCE($5,display_order), updated_at=now()
		WHERE id=$1 RETURNING id::text,name,published,is_adult,display_order`,
		id, command.Name, command.Published, command.Adult, command.Order,
	).Scan(&item.ID, &item.Name, &item.Published, &item.Adult, &item.Order)
	if err != nil {
		return application.Category{}, fmt.Errorf("update category: %w", err)
	}
	return item, nil
}
func (repository Repository) SaveChannel(ctx context.Context, channel application.Channel, playback application.PlaybackSource) (application.Channel, error) {
	encryptedURL, err := repository.cipher.Encrypt(playback.URL)
	if err != nil {
		return application.Channel{}, fmt.Errorf("encrypt channel source: %w", err)
	}
	parsed, err := url.Parse(playback.URL)
	if err != nil {
		return application.Channel{}, fmt.Errorf("parse channel source: %w", err)
	}
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return application.Channel{}, err
	}
	defer tx.Rollback(ctx)
	var sourceID string
	if err := tx.QueryRow(ctx, `INSERT INTO playback_sources(source_type,source_url_encrypted,source_host,active,validation_status,priority) VALUES ('HLS',$1,$2,TRUE,'PENDING',$3) RETURNING id::text`, encryptedURL, parsed.Hostname(), playback.Priority).Scan(&sourceID); err != nil {
		return application.Channel{}, fmt.Errorf("create channel source: %w", err)
	}
	err = tx.QueryRow(ctx, `INSERT INTO channels(category_id,playback_source_id,name,slug,age_rating,is_adult,featured,priority,published,active,logo_url,thumbnail_interval_minutes) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NULLIF($11,''),$12) RETURNING id::text`, channel.CategoryID, sourceID, channel.Name, slugify(channel.Name), defaultAgeRating(channel.AgeRating), channel.Adult, channel.Featured, channel.Priority, channel.Published, channel.Active, channel.LogoURL, channel.ThumbnailIntervalMinutes).Scan(&channel.ID)
	if err != nil {
		return application.Channel{}, fmt.Errorf("create channel: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return application.Channel{}, err
	}
	return channel, nil
}
func (repository Repository) ListChannels(ctx context.Context) ([]application.Channel, error) {
	rows, err := repository.database.Query(ctx, `SELECT id::text, category_id::text, name, age_rating, is_adult, published, active, featured, priority,COALESCE(artwork_url,''),COALESCE(logo_url,''),COALESCE((SELECT validation_status FROM playback_sources ps WHERE ps.id=channels.playback_source_id),'MISSING'),thumbnail_interval_minutes FROM channels WHERE archived_at IS NULL ORDER BY priority DESC, name`)
	if err != nil {
		return nil, fmt.Errorf("list admin channels: %w", err)
	}
	defer rows.Close()
	items := make([]application.Channel, 0)
	for rows.Next() {
		var item application.Channel
		if err := rows.Scan(&item.ID, &item.CategoryID, &item.Name, &item.AgeRating, &item.Adult, &item.Published, &item.Active, &item.Featured, &item.Priority, &item.ArtworkURL, &item.LogoURL, &item.SourceStatus, &item.ThumbnailIntervalMinutes); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (repository Repository) UpdateChannel(ctx context.Context, id string, command application.UpdateChannelCommand) (application.Channel, error) {
	var item application.Channel
	err := repository.database.QueryRow(ctx, `
		UPDATE channels SET category_id=COALESCE($2,category_id), name=COALESCE($3,name),
		age_rating=COALESCE($4,age_rating), published=COALESCE($5,published), active=COALESCE($6,active),
		featured=COALESCE($7,featured), priority=COALESCE($8,priority),is_adult=COALESCE($9,is_adult),logo_url=COALESCE($10,logo_url),thumbnail_interval_minutes=COALESCE($11,thumbnail_interval_minutes), updated_at=now()
		WHERE id=$1 RETURNING id::text,category_id::text,name,age_rating,is_adult,published,active,featured,priority,COALESCE(logo_url,''),thumbnail_interval_minutes`,
		id, command.CategoryID, command.Name, command.AgeRating, command.Published, command.Active, command.Featured, command.Priority, command.Adult, command.LogoURL, command.ThumbnailIntervalMinutes,
	).Scan(&item.ID, &item.CategoryID, &item.Name, &item.AgeRating, &item.Adult, &item.Published, &item.Active, &item.Featured, &item.Priority, &item.LogoURL, &item.ThumbnailIntervalMinutes)
	if err != nil {
		return application.Channel{}, fmt.Errorf("update channel: %w", err)
	}
	return item, nil
}

func (repository Repository) SaveSeries(ctx context.Context, item application.Series) (application.Series, error) {
	err := repository.database.QueryRow(ctx, `INSERT INTO series(title,slug,synopsis,age_rating,release_year,genres,cast_members,poster_url,backdrop_url,trailer_url,director,imdb_id,original_title,metadata_provider,metadata_provider_id,provider_rating,provider_vote_count,is_adult,published,featured,priority,age_rating_source,age_rating_country,age_rating_verified_at,rating_review,trailer_preview_url) VALUES($1,$2,$3,$4,NULLIF($5,0),$6,$7,NULLIF($8,''),NULLIF($9,''),NULLIF($10,''),NULLIF($11,''),NULLIF($12,''),NULLIF($13,''),NULLIF($14,''),NULLIF($15,''),$16,$17,$18,$19,$20,$21,$22,NULLIF($23,''),$24,$25::jsonb,NULLIF($26,'')) RETURNING id::text`, item.Title, slugify(item.Title), item.Description, defaultAgeRating(item.AgeRating), item.Year, item.Genres, item.Cast, item.PosterURL, item.BackdropURL, item.TrailerURL, item.Director, item.IMDbID, item.OriginalTitle, item.MetadataProvider, item.MetadataProviderID, item.ProviderRating, item.ProviderVoteCount, item.Adult, item.Published, item.Featured, item.Priority, item.AgeRatingSource, item.AgeRatingCountry, item.AgeRatingVerifiedAt, ratingReviewJSON(item.RatingReview), item.TrailerPreviewURL).Scan(&item.ID)
	if err != nil {
		return application.Series{}, fmt.Errorf("create series: %w", err)
	}
	return item, nil
}
func (repository Repository) ListSeries(ctx context.Context) ([]application.Series, error) {
	rows, err := repository.database.Query(ctx, `SELECT id::text,COALESCE(metadata_provider,''),COALESCE(metadata_provider_id,''),COALESCE(imdb_id,''),title,COALESCE(original_title,''),synopsis,COALESCE(release_year,0),age_rating,genres,cast_members,COALESCE(director,''),COALESCE(poster_url,''),COALESCE(backdrop_url,''),COALESCE(trailer_url,''),provider_rating,provider_vote_count,is_adult,published,featured,priority,age_rating_source,COALESCE(age_rating_country,''),age_rating_verified_at,rating_review,COALESCE(trailer_preview_url,'') FROM series WHERE archived_at IS NULL ORDER BY priority DESC,title`)
	if err != nil {
		return nil, fmt.Errorf("list series: %w", err)
	}
	defer rows.Close()
	items := []application.Series{}
	for rows.Next() {
		var item application.Series
		var review []byte
		if err := rows.Scan(&item.ID, &item.MetadataProvider, &item.MetadataProviderID, &item.IMDbID, &item.Title, &item.OriginalTitle, &item.Description, &item.Year, &item.AgeRating, &item.Genres, &item.Cast, &item.Director, &item.PosterURL, &item.BackdropURL, &item.TrailerURL, &item.ProviderRating, &item.ProviderVoteCount, &item.Adult, &item.Published, &item.Featured, &item.Priority, &item.AgeRatingSource, &item.AgeRatingCountry, &item.AgeRatingVerifiedAt, &review, &item.TrailerPreviewURL); err != nil {
			return nil, err
		}
		if len(review) > 0 {
			if err := json.Unmarshal(review, &item.RatingReview); err != nil {
				return nil, fmt.Errorf("decode series rating review: %w", err)
			}
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (repository Repository) UpdateSeries(ctx context.Context, id string, command application.UpdateSeriesCommand) (application.Series, error) {
	var item application.Series
	var review []byte
	err := repository.database.QueryRow(ctx, `UPDATE series SET title=COALESCE($2,title),synopsis=COALESCE($3,synopsis),published=COALESCE($4,published),featured=COALESCE($5,featured),priority=COALESCE($6,priority),release_year=COALESCE($7,release_year),age_rating=COALESCE($8,age_rating),poster_url=COALESCE($9,poster_url),backdrop_url=COALESCE($10,backdrop_url),genres=COALESCE($11,genres),cast_members=COALESCE($12,cast_members),director=COALESCE($13,director),trailer_url=COALESCE($14,trailer_url),is_adult=COALESCE($15,is_adult),age_rating_source=CASE WHEN $16::jsonb IS NOT NULL THEN 'EDITORIAL_VERIFIED' WHEN $8::text IS NOT NULL THEN CASE WHEN UPPER(BTRIM($8)) IN ('UNRATED','') THEN 'UNVERIFIED' ELSE 'EDITORIAL' END ELSE age_rating_source END,age_rating_country=CASE WHEN $16::jsonb IS NOT NULL THEN $16::jsonb->>'country' WHEN $8::text IS NOT NULL THEN NULL ELSE age_rating_country END,age_rating_verified_at=CASE WHEN $8::text IS NOT NULL THEN CASE WHEN UPPER(BTRIM($8)) IN ('UNRATED','') THEN NULL ELSE now() END ELSE age_rating_verified_at END,rating_review=CASE WHEN $8::text IS NOT NULL THEN $16::jsonb ELSE rating_review END,rating_conflict=CASE WHEN $16::jsonb IS NOT NULL THEN NULL ELSE rating_conflict END,trailer_preview_url=CASE WHEN $17::text IS NULL THEN trailer_preview_url ELSE NULLIF($17,'') END,updated_at=now() WHERE id=$1 RETURNING id::text,title,synopsis,COALESCE(release_year,0),age_rating,genres,cast_members,COALESCE(director,''),COALESCE(poster_url,''),COALESCE(backdrop_url,''),COALESCE(trailer_url,''),published,featured,priority,is_adult,age_rating_source,COALESCE(age_rating_country,''),age_rating_verified_at,rating_review,COALESCE(trailer_preview_url,'')`, id, command.Title, command.Description, command.Published, command.Featured, command.Priority, command.Year, command.AgeRating, command.PosterURL, command.BackdropURL, command.Genres, command.Cast, command.Director, command.TrailerURL, command.Adult, ratingReviewJSON(command.RatingDecision), command.TrailerPreviewURL).Scan(&item.ID, &item.Title, &item.Description, &item.Year, &item.AgeRating, &item.Genres, &item.Cast, &item.Director, &item.PosterURL, &item.BackdropURL, &item.TrailerURL, &item.Published, &item.Featured, &item.Priority, &item.Adult, &item.AgeRatingSource, &item.AgeRatingCountry, &item.AgeRatingVerifiedAt, &review, &item.TrailerPreviewURL)
	if err != nil {
		return application.Series{}, fmt.Errorf("update series: %w", err)
	}
	if len(review) > 0 {
		if err := json.Unmarshal(review, &item.RatingReview); err != nil {
			return application.Series{}, err
		}
	}
	return item, nil
}

func ratingReviewJSON(review *application.RatingDecision) any {
	if review == nil {
		return nil
	}
	encoded, _ := json.Marshal(review)
	return string(encoded)
}
func (repository Repository) SeriesHasPlayableEpisode(ctx context.Context, seriesID string) (bool, error) {
	var playable bool
	err := repository.database.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1
		FROM seasons s
		JOIN episodes e ON e.season_id=s.id
		JOIN playback_sources ps ON ps.id=e.playback_source_id
		WHERE s.series_id=$1
		  AND s.archived_at IS NULL
		  AND e.archived_at IS NULL
		  AND e.published=TRUE
		  AND ps.active=TRUE
		  AND ps.validation_status='VALID'
	)`, seriesID).Scan(&playable)
	if err != nil {
		return false, fmt.Errorf("check playable series: %w", err)
	}
	return playable, nil
}
func (repository Repository) SaveSeason(ctx context.Context, item application.Season) (application.Season, error) {
	err := repository.database.QueryRow(ctx, `INSERT INTO seasons(series_id,season_number,title,display_order) VALUES($1,$2,NULLIF($3,''),$4) RETURNING id::text`, item.SeriesID, item.Number, item.Title, item.Order).Scan(&item.ID)
	if err != nil {
		return application.Season{}, fmt.Errorf("create season: %w", err)
	}
	return item, nil
}
func (repository Repository) ListSeasons(ctx context.Context, seriesID string) ([]application.Season, error) {
	rows, err := repository.database.Query(ctx, `SELECT id::text,series_id::text,season_number,COALESCE(title,''),display_order FROM seasons WHERE series_id=$1 AND archived_at IS NULL ORDER BY display_order,season_number`, seriesID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []application.Season{}
	for rows.Next() {
		var item application.Season
		if err := rows.Scan(&item.ID, &item.SeriesID, &item.Number, &item.Title, &item.Order); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (repository Repository) SaveEpisode(ctx context.Context, item application.Episode, playback application.PlaybackSource) (application.Episode, error) {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return application.Episode{}, err
	}
	defer tx.Rollback(ctx)
	var sourceID *string
	if strings.TrimSpace(playback.URL) != "" {
		encrypted, encErr := repository.cipher.Encrypt(playback.URL)
		if encErr != nil {
			return application.Episode{}, encErr
		}
		parsed, parseErr := url.Parse(playback.URL)
		if parseErr != nil {
			return application.Episode{}, parseErr
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO playback_sources(source_type,source_url_encrypted,source_host,active,validation_status,priority) VALUES($1,$2,$3,TRUE,'PENDING',0) RETURNING id::text`, playback.Type, encrypted, parsed.Hostname()).Scan(&id); err != nil {
			return application.Episode{}, err
		}
		sourceID = &id
	}
	method, status := introDetectionState(item.IntroStartSeconds, item.IntroEndSeconds)
	if method != "MANUAL" && sourceID != nil {
		status = "PENDING"
	}
	creditsMethod, creditsStatus := creditsDetectionState(item.CreditsStartSeconds)
	err = tx.QueryRow(ctx, `INSERT INTO episodes(season_id,playback_source_id,episode_number,title,synopsis,duration_seconds,thumbnail_url,intro_start_seconds,intro_end_seconds,credits_start_seconds,published,display_order,intro_detection_method,intro_detection_status,credits_detection_method,credits_detection_status) VALUES($1,$2,$3,$4,$5,NULLIF($6,0)*60,NULLIF($7,''),$8,$9,NULLIF($10,0),$11,$12,$13,$14,$15,$16) RETURNING id::text`, item.SeasonID, sourceID, item.Number, item.Title, item.Description, item.RuntimeMinutes, item.ThumbnailURL, item.IntroStartSeconds, item.IntroEndSeconds, item.CreditsStartSeconds, item.Published, item.Order, method, status, creditsMethod, creditsStatus).Scan(&item.ID)
	if err != nil {
		return application.Episode{}, fmt.Errorf("create episode: %w", err)
	}
	if sourceID != nil {
		if _, err = tx.Exec(ctx, `INSERT INTO intro_detection_jobs(season_id,status,next_attempt_at,requested_at) VALUES($1,'PENDING',now(),now()) ON CONFLICT(season_id) DO UPDATE SET status='PENDING',next_attempt_at=now(),requested_at=now(),completed_at=NULL,last_error=NULL`, item.SeasonID); err != nil {
			return application.Episode{}, fmt.Errorf("queue intro detection: %w", err)
		}
	}
	item.IntroDetectionMethod, item.IntroDetectionStatus = method, status
	item.CreditsDetectionMethod, item.CreditsDetectionStatus = creditsMethod, creditsStatus
	if err := tx.Commit(ctx); err != nil {
		return application.Episode{}, err
	}
	return item, nil
}

func creditsDetectionState(startSeconds int64) (method, status string) {
	if startSeconds > 0 {
		return "MANUAL", "CONFIRMED"
	}
	return "NONE", "NOT_ANALYZED"
}

func introDetectionState(startSeconds, endSeconds int64) (method, status string) {
	if endSeconds > startSeconds {
		return "MANUAL", "CONFIRMED"
	}
	return "NONE", "NOT_ANALYZED"
}

func (repository Repository) ListEpisodes(ctx context.Context, seasonID string) ([]application.Episode, error) {
	rows, err := repository.database.Query(ctx, `SELECT id::text,season_id::text,episode_number,title,synopsis,COALESCE(duration_seconds/60,0),COALESCE(thumbnail_url,''),COALESCE(intro_start_seconds,0),COALESCE(intro_end_seconds,0),COALESCE(credits_start_seconds,0),published,display_order,COALESCE(artwork_url,''),COALESCE((SELECT validation_status FROM playback_sources ps WHERE ps.id=episodes.playback_source_id),'MISSING'),intro_detection_method,intro_detection_status,intro_detection_confidence,intro_suggested_start_seconds,intro_suggested_end_seconds,credits_detection_method,credits_detection_status,credits_detection_confidence,credits_suggested_start_seconds FROM episodes WHERE season_id=$1 AND archived_at IS NULL ORDER BY display_order,episode_number`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []application.Episode{}
	for rows.Next() {
		var item application.Episode
		if err := rows.Scan(&item.ID, &item.SeasonID, &item.Number, &item.Title, &item.Description, &item.RuntimeMinutes, &item.ThumbnailURL, &item.IntroStartSeconds, &item.IntroEndSeconds, &item.CreditsStartSeconds, &item.Published, &item.Order, &item.ArtworkURL, &item.SourceStatus, &item.IntroDetectionMethod, &item.IntroDetectionStatus, &item.IntroDetectionConfidence, &item.IntroSuggestedStart, &item.IntroSuggestedEnd, &item.CreditsDetectionMethod, &item.CreditsDetectionStatus, &item.CreditsDetectionConfidence, &item.CreditsSuggestedStart); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return items, nil
	}
	byEpisode := make(map[string]*application.Episode, len(items))
	for index := range items {
		byEpisode[items[index].ID] = &items[index]
	}
	evidenceRows, err := repository.database.Query(ctx, `SELECT evidence.episode_id::text,evidence.kind,evidence.scope,evidence.start_seconds,evidence.end_seconds,COALESCE(evidence.raw_start_seconds,0),COALESCE(evidence.raw_end_seconds,0),evidence.confidence,evidence.audio_score,COALESCE(evidence.visual_score,0),evidence.support_count,evidence.compared_count,evidence.class FROM episode_detection_evidence evidence JOIN episodes episode ON episode.id=evidence.episode_id WHERE episode.season_id=$1 AND evidence.algorithm_version LIKE 'intro-v4-%' ORDER BY evidence.episode_id,evidence.kind,evidence.scope,evidence.created_at DESC`, seasonID)
	if err != nil {
		return nil, fmt.Errorf("list v4 detection evidence: %w", err)
	}
	defer evidenceRows.Close()
	for evidenceRows.Next() {
		var episodeID string
		var evidence application.EpisodeDetectionEvidence
		if err := evidenceRows.Scan(&episodeID, &evidence.Kind, &evidence.Scope, &evidence.StartSeconds, &evidence.EndSeconds, &evidence.RawStartSeconds, &evidence.RawEndSeconds, &evidence.Confidence, &evidence.AudioScore, &evidence.VisualScore, &evidence.SupportCount, &evidence.ComparedCount, &evidence.Class); err != nil {
			return nil, fmt.Errorf("scan v4 detection evidence: %w", err)
		}
		if item := byEpisode[episodeID]; item != nil {
			item.DetectionEvidence = append(item.DetectionEvidence, evidence)
		}
	}
	if err := evidenceRows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
func (repository Repository) UpdateSeason(ctx context.Context, id string, command application.UpdateSeasonCommand) (application.Season, error) {
	var item application.Season
	err := repository.database.QueryRow(ctx, `UPDATE seasons SET season_number=COALESCE($2,season_number),title=COALESCE($3,title),display_order=COALESCE($4,display_order) WHERE id=$1 AND archived_at IS NULL RETURNING id::text,series_id::text,season_number,COALESCE(title,''),display_order`, id, command.Number, command.Title, command.Order).Scan(&item.ID, &item.SeriesID, &item.Number, &item.Title, &item.Order)
	if err != nil {
		return application.Season{}, fmt.Errorf("update season: %w", err)
	}
	return item, nil
}
func (repository Repository) UpdateEpisode(ctx context.Context, id string, command application.UpdateEpisodeCommand) (application.Episode, error) {
	var item application.Episode
	err := repository.database.QueryRow(ctx, `UPDATE episodes SET title=COALESCE($2,title),synopsis=COALESCE($3,synopsis),published=COALESCE($4,published),intro_start_seconds=COALESCE($5,intro_start_seconds),intro_end_seconds=COALESCE($6,intro_end_seconds),credits_start_seconds=COALESCE($7,credits_start_seconds),display_order=COALESCE($8,display_order),episode_number=COALESCE($9,episode_number),thumbnail_url=COALESCE($10,thumbnail_url),artwork_url=COALESCE($10,artwork_url),intro_detection_method=CASE WHEN ($5::bigint IS NOT NULL OR $6::bigint IS NOT NULL) AND COALESCE($6::bigint,intro_end_seconds)>COALESCE($5::bigint,intro_start_seconds) THEN 'MANUAL' WHEN $5::bigint IS NOT NULL OR $6::bigint IS NOT NULL THEN 'NONE' ELSE intro_detection_method END,intro_detection_status=CASE WHEN ($5::bigint IS NOT NULL OR $6::bigint IS NOT NULL) AND COALESCE($6::bigint,intro_end_seconds)>COALESCE($5::bigint,intro_start_seconds) THEN 'CONFIRMED' WHEN $5::bigint IS NOT NULL OR $6::bigint IS NOT NULL THEN 'NOT_ANALYZED' ELSE intro_detection_status END,intro_detection_confidence=CASE WHEN $5::bigint IS NOT NULL OR $6::bigint IS NOT NULL THEN NULL ELSE intro_detection_confidence END,credits_detection_method=CASE WHEN $7::bigint IS NOT NULL AND $7::bigint > 0 THEN 'MANUAL' WHEN $7::bigint IS NOT NULL THEN 'NONE' ELSE credits_detection_method END,credits_detection_status=CASE WHEN $7::bigint IS NOT NULL AND $7::bigint > 0 THEN 'CONFIRMED' WHEN $7::bigint IS NOT NULL THEN 'NOT_ANALYZED' ELSE credits_detection_status END,credits_detection_confidence=CASE WHEN $7::bigint IS NOT NULL THEN NULL ELSE credits_detection_confidence END,credits_suggested_start_seconds=CASE WHEN $7::bigint IS NOT NULL THEN NULL ELSE credits_suggested_start_seconds END WHERE id=$1 RETURNING id::text,season_id::text,episode_number,title,synopsis,COALESCE(duration_seconds/60,0),COALESCE(thumbnail_url,''),COALESCE(intro_start_seconds,0),COALESCE(intro_end_seconds,0),COALESCE(credits_start_seconds,0),published,display_order,intro_detection_method,intro_detection_status,intro_detection_confidence,intro_suggested_start_seconds,intro_suggested_end_seconds,credits_detection_method,credits_detection_status,credits_detection_confidence,credits_suggested_start_seconds`, id, command.Title, command.Description, command.Published, command.IntroStartSeconds, command.IntroEndSeconds, command.CreditsStartSeconds, command.Order, command.Number, command.ThumbnailURL).Scan(&item.ID, &item.SeasonID, &item.Number, &item.Title, &item.Description, &item.RuntimeMinutes, &item.ThumbnailURL, &item.IntroStartSeconds, &item.IntroEndSeconds, &item.CreditsStartSeconds, &item.Published, &item.Order, &item.IntroDetectionMethod, &item.IntroDetectionStatus, &item.IntroDetectionConfidence, &item.IntroSuggestedStart, &item.IntroSuggestedEnd, &item.CreditsDetectionMethod, &item.CreditsDetectionStatus, &item.CreditsDetectionConfidence, &item.CreditsSuggestedStart)
	if err != nil {
		return application.Episode{}, fmt.Errorf("update episode: %w", err)
	}
	return item, nil
}

func (repository Repository) IntroDetectionAdult(ctx context.Context, entityType, entityID string) (bool, error) {
	query := `SELECT s.is_adult OR EXISTS (
		SELECT 1 FROM episodes e WHERE e.season_id=se.id AND e.is_adult
	) FROM seasons se JOIN series s ON s.id=se.series_id `
	switch entityType {
	case "SEASON":
		query += `WHERE se.id=$1`
	case "EPISODE":
		query += `WHERE se.id=(SELECT season_id FROM episodes WHERE id=$1)`
	default:
		return false, application.ErrUnsupportedContentType
	}
	var adult bool
	if err := repository.database.QueryRow(ctx, query, entityID).Scan(&adult); err != nil {
		return false, fmt.Errorf("read intro detection classification: %w", err)
	}
	return adult, nil
}

func (repository Repository) QueueIntroDetectionForEpisode(ctx context.Context, episodeID string) error {
	var seasonID string
	if err := repository.database.QueryRow(ctx, `SELECT season_id::text FROM episodes WHERE id=$1`, episodeID).Scan(&seasonID); err != nil {
		return fmt.Errorf("episode season: %w", err)
	}
	return repository.QueueIntroDetection(ctx, seasonID)
}

func (repository Repository) QueueMarkerAnalysis(ctx context.Context, entityType, entityID string) error {
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	var query string
	switch entityType {
	case "EPISODE":
		query = `
			INSERT INTO marker_analysis_jobs(episode_id,status,stage,progress_percent,run_id,requested_at,next_attempt_at,updated_at)
			VALUES($1,'PENDING','QUEUED',0,gen_random_uuid(),now(),now(),now())
			ON CONFLICT(episode_id) WHERE episode_id IS NOT NULL DO UPDATE SET
				run_id=gen_random_uuid(),status='PENDING',stage='QUEUED',progress_percent=0,
				source_fingerprint='',current_message='',safe_error=NULL,attempts=0,
				requested_at=now(),next_attempt_at=now(),started_at=NULL,completed_at=NULL,updated_at=now()`
	case "MOVIE":
		query = `
			INSERT INTO marker_analysis_jobs(movie_id,status,stage,progress_percent,run_id,requested_at,next_attempt_at,updated_at)
			VALUES($1,'PENDING','QUEUED',0,gen_random_uuid(),now(),now(),now())
			ON CONFLICT(movie_id) WHERE movie_id IS NOT NULL DO UPDATE SET
				run_id=gen_random_uuid(),status='PENDING',stage='QUEUED',progress_percent=0,
				source_fingerprint='',current_message='',safe_error=NULL,attempts=0,
				requested_at=now(),next_attempt_at=now(),started_at=NULL,completed_at=NULL,updated_at=now()`
	default:
		return fmt.Errorf("queue marker analysis: unsupported entity type %q", entityType)
	}
	if _, err := repository.database.Exec(ctx, query, entityID); err != nil {
		return fmt.Errorf("queue marker analysis: %w", err)
	}
	return nil
}

func (repository Repository) GetMarkerAnalysisProgress(ctx context.Context, entityType, entityID string) (application.MarkerAnalysisProgress, error) {
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	column := ""
	switch entityType {
	case "EPISODE":
		column = "episode_id"
	case "MOVIE":
		column = "movie_id"
	default:
		return application.MarkerAnalysisProgress{}, fmt.Errorf("marker analysis progress: unsupported entity type %q", entityType)
	}
	var progress application.MarkerAnalysisProgress
	err := repository.database.QueryRow(ctx, `SELECT id::text,status,stage,progress_percent,run_id::text,current_message,COALESCE(safe_error,''),updated_at FROM marker_analysis_jobs WHERE `+column+`=$1`, entityID).
		Scan(&progress.ID, &progress.Status, &progress.Stage, &progress.ProgressPercent, &progress.RunID, &progress.Message, &progress.SafeError, &progress.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.MarkerAnalysisProgress{Status: "IDLE", Stage: "IDLE"}, nil
	}
	if err != nil {
		return application.MarkerAnalysisProgress{}, fmt.Errorf("marker analysis progress: %w", err)
	}
	return progress, nil
}

func (repository Repository) ListMarkerCertifications(ctx context.Context, entityType, entityID string) ([]application.MarkerCertificationAudit, error) {
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	column := ""
	switch entityType {
	case "EPISODE":
		column = "episode_id"
	case "MOVIE":
		column = "movie_id"
	default:
		return nil, fmt.Errorf("list marker certifications: unsupported entity type %q", entityType)
	}
	rows, err := repository.database.Query(ctx, `
		SELECT kind,status,locked,predicted_start_millis,predicted_end_millis,published_start_millis,published_end_millis,
			COALESCE(existence_confidence,0),COALESCE(boundary_confidence,0),decision_reason,evidence
		FROM marker_certifications WHERE `+column+`=$1
		ORDER BY CASE kind WHEN 'INTRO' THEN 1 WHEN 'CREDITS' THEN 2 ELSE 3 END`, entityID)
	if err != nil {
		return nil, fmt.Errorf("list marker certifications: %w", err)
	}
	defer rows.Close()
	items := make([]application.MarkerCertificationAudit, 0, 3)
	for rows.Next() {
		var item application.MarkerCertificationAudit
		var evidence []byte
		if err := rows.Scan(&item.Kind, &item.Status, &item.Locked, &item.PredictedStartMillis, &item.PredictedEndMillis, &item.PublishedStartMillis, &item.PublishedEndMillis, &item.ExistenceConfidence, &item.BoundaryConfidence, &item.Reason, &evidence); err != nil {
			return nil, fmt.Errorf("scan marker certification: %w", err)
		}
		if err := json.Unmarshal(evidence, &item.Evidence); err != nil {
			return nil, fmt.Errorf("decode marker certification evidence: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (repository Repository) ReviewMarkerCertification(ctx context.Context, entityType, entityID string, review application.MarkerCertificationReview) error {
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	column := ""
	switch entityType {
	case "EPISODE":
		column = "episode_id"
	case "MOVIE":
		column = "movie_id"
	default:
		return fmt.Errorf("review marker certification: unsupported entity type %q", entityType)
	}
	var query string
	var args []any
	switch review.Command.Action {
	case application.MarkerReviewConfirm:
		query = `UPDATE marker_certifications
			SET status='HUMAN_CERTIFIED',locked=TRUE,
				published_start_millis=CASE WHEN predicted_start_millis=0 THEN 0 WHEN kind='INTRO' THEN predicted_start_millis ELSE predicted_start_millis+600 END,
				published_end_millis=predicted_end_millis,human_reviewed_by=$3,locked_at=now(),updated_at=now()
			WHERE ` + column + `=$1 AND kind=$2`
		args = []any{entityID, review.Command.Kind, review.ActorID}
	case application.MarkerReviewCorrect:
		query = markerCertificationCorrectSQL(column)
		args = []any{entityID, review.Command.Kind, review.Command.StartMillis, review.Command.EndMillis, review.ActorID}
	case application.MarkerReviewReject:
		query = `UPDATE marker_certifications
			SET status='REJECTED',locked=FALSE,published_start_millis=0,published_end_millis=0,
				human_reviewed_by=$3,locked_at=NULL,
				evidence=evidence || jsonb_build_object('human_rejection',TRUE),updated_at=now()
			WHERE ` + column + `=$1 AND kind=$2`
		args = []any{entityID, review.Command.Kind, review.ActorID}
	default:
		return fmt.Errorf("review marker certification: unsupported action %q", review.Command.Action)
	}
	tag, err := repository.database.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("review marker certification: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("review marker certification: marker not found")
	}
	return nil
}

func markerCertificationCorrectSQL(column string) string {
	return `UPDATE marker_certifications
		SET status='HUMAN_CERTIFIED',locked=TRUE,predicted_start_millis=$3::bigint,predicted_end_millis=$4::bigint,
			published_start_millis=CASE WHEN kind='INTRO' THEN $3::bigint ELSE $3::bigint+600::bigint END,published_end_millis=$4::bigint,human_reviewed_by=$5,locked_at=now(),
			evidence=evidence || jsonb_build_object('human_correction',jsonb_build_object('start_millis',$3::bigint,'end_millis',$4::bigint)),updated_at=now()
		WHERE ` + column + `=$1 AND kind=$2`
}

func (repository Repository) ClaimMarkerAnalysisJob(ctx context.Context) (application.MarkerAnalysisJob, error) {
	var job application.MarkerAnalysisJob
	var encryptedURL []byte
	err := repository.database.QueryRow(ctx, `
		WITH due AS (
			SELECT j.id
			FROM marker_analysis_jobs j
			LEFT JOIN episodes e ON e.id=j.episode_id
			LEFT JOIN movies m ON m.id=j.movie_id
			JOIN playback_sources ps ON ps.id=COALESCE(e.playback_source_id,m.playback_source_id)
			WHERE ps.active=TRUE AND ps.validation_status='VALID' AND (
				(j.status IN ('PENDING','FAILED') AND j.attempts<3 AND j.next_attempt_at<=now()) OR
				(j.status='RUNNING' AND j.started_at<now()-interval '45 minutes')
			)
			ORDER BY j.requested_at
			FOR UPDATE OF j SKIP LOCKED
			LIMIT 1
		), claimed AS (
			UPDATE marker_analysis_jobs j
			SET status='RUNNING',stage='PROBING',progress_percent=5,current_message='Comprobando la fuente antes de analizarla.',safe_error=NULL,
				attempts=j.attempts+1,started_at=now(),completed_at=NULL,updated_at=now()
			FROM due
			WHERE j.id=due.id
			RETURNING j.id::text AS id,j.run_id::text AS run_id,
				CASE WHEN j.episode_id IS NOT NULL THEN 'EPISODE' ELSE 'MOVIE' END AS entity_type,
				COALESCE(j.episode_id,j.movie_id)::text AS entity_id,j.analyzer_version AS analyzer_version,
				j.episode_id AS episode_id,j.movie_id AS movie_id
		)
		SELECT c.id,c.run_id,c.entity_type,c.entity_id,c.analyzer_version,
			ps.id::text,ps.source_url_encrypted,ps.source_type,ps.active,ps.priority
		FROM claimed c
		LEFT JOIN episodes e ON e.id=c.episode_id
		LEFT JOIN movies m ON m.id=c.movie_id
		JOIN playback_sources ps ON ps.id=COALESCE(e.playback_source_id,m.playback_source_id)`).
		Scan(&job.ID, &job.RunID, &job.EntityType, &job.EntityID, &job.AnalyzerVersion,
			&job.Source.ID, &encryptedURL, &job.Source.Type, &job.Source.Enabled, &job.Source.Priority)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.MarkerAnalysisJob{}, application.ErrNoMarkerAnalysisJob
	}
	if err != nil {
		return application.MarkerAnalysisJob{}, fmt.Errorf("claim marker analysis: %w", err)
	}
	job.Source.URL, err = repository.cipher.Decrypt(encryptedURL)
	if err != nil {
		return application.MarkerAnalysisJob{}, fmt.Errorf("decrypt marker analysis source: %w", err)
	}
	job.SourceFingerprint = sourceIdentityFingerprint(job.Source.URL)
	return job, nil
}

func (repository Repository) StoreMediaFeatures(ctx context.Context, job application.MarkerAnalysisJob, features application.MediaFeatureSet) error {
	manifest, err := json.Marshal(map[string]any{"schema": "credits-v5-features", "features": features})
	if err != nil {
		return fmt.Errorf("encode media features: %w", err)
	}
	var query string
	switch job.EntityType {
	case "EPISODE":
		query = `
			INSERT INTO media_analysis_artifacts(episode_id,source_fingerprint,analyzer_version,status,duration_millis,feature_manifest,updated_at)
			VALUES($1,$2,$3,'COMPLETED',$4,$5,now())
			ON CONFLICT(episode_id,source_fingerprint,analyzer_version) WHERE episode_id IS NOT NULL DO UPDATE SET
				status='COMPLETED',duration_millis=EXCLUDED.duration_millis,feature_manifest=EXCLUDED.feature_manifest,error_message=NULL,updated_at=now()`
	case "MOVIE":
		query = `
			INSERT INTO media_analysis_artifacts(movie_id,source_fingerprint,analyzer_version,status,duration_millis,feature_manifest,updated_at)
			VALUES($1,$2,$3,'COMPLETED',$4,$5,now())
			ON CONFLICT(movie_id,source_fingerprint,analyzer_version) WHERE movie_id IS NOT NULL DO UPDATE SET
				status='COMPLETED',duration_millis=EXCLUDED.duration_millis,feature_manifest=EXCLUDED.feature_manifest,error_message=NULL,updated_at=now()`
	default:
		return fmt.Errorf("store media features: unsupported entity type %q", job.EntityType)
	}
	if _, err := repository.database.Exec(ctx, query, job.EntityID, job.SourceFingerprint, markerAnalyzerVersion(job), features.DurationMillis, manifest); err != nil {
		return fmt.Errorf("store media features: %w", err)
	}
	return nil
}

func (repository Repository) StoreMarkerCertification(ctx context.Context, job application.MarkerAnalysisJob, evidence domain.MarkerCertificationEvidence, certification domain.MarkerCertification) error {
	payload, err := json.Marshal(evidence)
	if err != nil {
		return fmt.Errorf("encode marker certification: %w", err)
	}
	publishedStart, publishedEnd := publishedMarkerBounds(evidence, certification)
	var query string
	switch job.EntityType {
	case "EPISODE":
		query = `
			INSERT INTO marker_certifications(episode_id,kind,status,locked,predicted_start_millis,predicted_end_millis,published_start_millis,published_end_millis,existence_confidence,boundary_confidence,source_fingerprint,analyzer_version,decision_reason,evidence,updated_at)
			VALUES($1,$2,$3,FALSE,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,now())
			ON CONFLICT(episode_id,kind) WHERE episode_id IS NOT NULL DO UPDATE SET
				status=EXCLUDED.status,predicted_start_millis=EXCLUDED.predicted_start_millis,predicted_end_millis=EXCLUDED.predicted_end_millis,
				published_start_millis=EXCLUDED.published_start_millis,published_end_millis=EXCLUDED.published_end_millis,
				existence_confidence=EXCLUDED.existence_confidence,boundary_confidence=EXCLUDED.boundary_confidence,
				source_fingerprint=EXCLUDED.source_fingerprint,analyzer_version=EXCLUDED.analyzer_version,decision_reason=EXCLUDED.decision_reason,
				evidence=EXCLUDED.evidence,updated_at=now()
			WHERE marker_certifications.locked=FALSE AND marker_certifications.status NOT IN ('HUMAN_CERTIFIED','MANUAL')`
	case "MOVIE":
		query = `
			INSERT INTO marker_certifications(movie_id,kind,status,locked,predicted_start_millis,predicted_end_millis,published_start_millis,published_end_millis,existence_confidence,boundary_confidence,source_fingerprint,analyzer_version,decision_reason,evidence,updated_at)
			VALUES($1,$2,$3,FALSE,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,now())
			ON CONFLICT(movie_id,kind) WHERE movie_id IS NOT NULL DO UPDATE SET
				status=EXCLUDED.status,predicted_start_millis=EXCLUDED.predicted_start_millis,predicted_end_millis=EXCLUDED.predicted_end_millis,
				published_start_millis=EXCLUDED.published_start_millis,published_end_millis=EXCLUDED.published_end_millis,
				existence_confidence=EXCLUDED.existence_confidence,boundary_confidence=EXCLUDED.boundary_confidence,
				source_fingerprint=EXCLUDED.source_fingerprint,analyzer_version=EXCLUDED.analyzer_version,decision_reason=EXCLUDED.decision_reason,
				evidence=EXCLUDED.evidence,updated_at=now()
			WHERE marker_certifications.locked=FALSE AND marker_certifications.status NOT IN ('HUMAN_CERTIFIED','MANUAL')`
	default:
		return fmt.Errorf("store marker certification: unsupported entity type %q", job.EntityType)
	}
	if _, err := repository.database.Exec(ctx, query, job.EntityID, evidence.Kind, certification.Status,
		evidence.StartMillis, evidence.EndMillis, publishedStart, publishedEnd,
		evidence.ExistenceConfidence, evidence.BoundaryConfidence, job.SourceFingerprint, markerAnalyzerVersion(job), certification.Reason, payload); err != nil {
		return fmt.Errorf("store marker certification: %w", err)
	}
	return nil
}

func (repository Repository) UpdateMarkerAnalysisProgress(ctx context.Context, job application.MarkerAnalysisJob, progress application.MarkerAnalysisProgress) error {
	_, err := repository.database.Exec(ctx, `
		UPDATE marker_analysis_jobs
		SET status=$3,stage=$4,progress_percent=$5,current_message=$6,safe_error=NULLIF($7,''),updated_at=now()
		WHERE id=$1 AND run_id=$2 AND status IN ('RUNNING','FAILED')`,
		job.ID, job.RunID, progress.Status, progress.Stage, progress.ProgressPercent, progress.Message, progress.SafeError)
	if err != nil {
		return fmt.Errorf("update marker analysis progress: %w", err)
	}
	return nil
}

func (repository Repository) CompleteMarkerAnalysis(ctx context.Context, job application.MarkerAnalysisJob) error {
	_, err := repository.database.Exec(ctx, `UPDATE marker_analysis_jobs SET status='COMPLETED',stage='COMPLETED',progress_percent=100,completed_at=now(),safe_error=NULL,updated_at=now() WHERE id=$1 AND run_id=$2 AND status='RUNNING'`, job.ID, job.RunID)
	if err != nil {
		return fmt.Errorf("complete marker analysis: %w", err)
	}
	return nil
}

func (repository Repository) FailMarkerAnalysis(ctx context.Context, job application.MarkerAnalysisJob, _ error) error {
	_, err := repository.database.Exec(ctx, `UPDATE marker_analysis_jobs SET status='FAILED',stage='FAILED',safe_error='ANALYSIS_FAILED',next_attempt_at=now()+CASE WHEN attempts>=3 THEN interval '2 hours' ELSE interval '15 minutes' END,completed_at=now(),updated_at=now() WHERE id=$1 AND run_id=$2 AND status='RUNNING'`, job.ID, job.RunID)
	if err != nil {
		return fmt.Errorf("fail marker analysis: %w", err)
	}
	return nil
}

func (repository Repository) ListLegacyMarkerEvidence(ctx context.Context, job application.MarkerAnalysisJob) ([]domain.SegmentEvidence, error) {
	if job.EntityType != "EPISODE" {
		return nil, nil
	}
	rows, err := repository.database.Query(ctx, `
		SELECT kind,algorithm_version,scope,start_seconds,end_seconds,
			audio_score,COALESCE(visual_score,0),COALESCE(scene_score,0),COALESCE(text_score,0),
			coverage_score,position_score,confidence,support_count,compared_count,class
		FROM episode_detection_evidence
		WHERE episode_id=$1 AND scope='SEASON_CONSENSUS' AND algorithm_version LIKE 'intro-v4-%'
		ORDER BY created_at DESC`, job.EntityID)
	if err != nil {
		return nil, fmt.Errorf("list legacy marker evidence: %w", err)
	}
	defer rows.Close()
	items := make([]domain.SegmentEvidence, 0, 3)
	for rows.Next() {
		var item domain.SegmentEvidence
		item.EpisodeID = job.EntityID
		if err := rows.Scan(&item.Kind, &item.AlgorithmVersion, &item.Scope, &item.StartSeconds, &item.EndSeconds,
			&item.AudioScore, &item.VisualScore, &item.SceneScore, &item.TextScore,
			&item.CoverageScore, &item.PositionScore, &item.Confidence, &item.SupportCount, &item.ComparedCount, &item.Class); err != nil {
			return nil, fmt.Errorf("scan legacy marker evidence: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func sourceIdentityFingerprint(sourceURL string) string {
	sum := sha256.Sum256([]byte(sourceURL))
	return fmt.Sprintf("sha256:%x", sum[:])
}

func markerAnalyzerVersion(job application.MarkerAnalysisJob) string {
	if job.AnalyzerVersion != "" {
		return job.AnalyzerVersion
	}
	return "credits-v5"
}

func publishedMarkerBounds(evidence domain.MarkerCertificationEvidence, certification domain.MarkerCertification) (int64, int64) {
	if !certification.PlaybackEligible() {
		return 0, 0
	}
	const safetyOffsetMillis int64 = 600
	start := evidence.StartMillis
	if evidence.Kind != domain.DetectionIntro {
		start += safetyOffsetMillis
	}
	end := evidence.EndMillis
	if evidence.Kind == domain.DetectionIntro && end > 0 && end <= start {
		return 0, 0
	}
	return start, end
}

func (repository Repository) QueueIntroDetection(ctx context.Context, seasonID string) error {
	_, err := repository.database.Exec(ctx, `INSERT INTO intro_detection_jobs(season_id,status,stage,progress_percent,next_attempt_at,requested_at,updated_at) VALUES($1,'PENDING','QUEUED',0,now(),now(),now()) ON CONFLICT(season_id) DO UPDATE SET run_id=gen_random_uuid(),status='PENDING',stage='QUEUED',progress_percent=0,episodes_total=0,episodes_completed=0,eligible_episode_count=0,current_episode_id=NULL,windows_total=0,windows_completed=0,next_attempt_at=now(),requested_at=now(),completed_at=NULL,last_error=NULL,result_code=NULL,result_message=NULL,updated_at=now() WHERE intro_detection_jobs.status <> 'RUNNING'`, seasonID)
	if err != nil {
		return fmt.Errorf("queue intro detection: %w", err)
	}
	_, err = repository.database.Exec(ctx, `UPDATE episodes SET intro_detection_status=CASE WHEN intro_detection_method<>'MANUAL' THEN 'PENDING' ELSE intro_detection_status END,credits_detection_status=CASE WHEN credits_detection_method<>'MANUAL' THEN 'PENDING' ELSE credits_detection_status END WHERE season_id=$1`, seasonID)
	return err
}

func (repository Repository) ClaimIntroDetectionJob(ctx context.Context) (application.IntroDetectionJob, error) {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return application.IntroDetectionJob{}, err
	}
	defer tx.Rollback(ctx)
	var job application.IntroDetectionJob
	err = tx.QueryRow(ctx, `SELECT season_id::text,run_id::text FROM intro_detection_jobs WHERE status IN ('PENDING','FAILED') AND next_attempt_at<=now() ORDER BY requested_at FOR UPDATE SKIP LOCKED LIMIT 1`).Scan(&job.SeasonID, &job.RunID)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.IntroDetectionJob{}, application.ErrNoIntroDetectionJob
	}
	if err != nil {
		return application.IntroDetectionJob{}, fmt.Errorf("claim intro detection: %w", err)
	}
	if _, err = tx.Exec(ctx, `UPDATE intro_detection_jobs SET status='RUNNING',stage='PROBING_SOURCES',progress_percent=5,started_at=now(),attempts=attempts+1,updated_at=now() WHERE season_id=$1`, job.SeasonID); err != nil {
		return application.IntroDetectionJob{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return application.IntroDetectionJob{}, err
	}
	rows, err := repository.database.Query(ctx, `SELECT e.id::text,ps.id::text,ps.source_url_encrypted,ps.source_type,ps.active,ps.priority FROM episodes e JOIN playback_sources ps ON ps.id=e.playback_source_id WHERE e.season_id=$1 AND e.archived_at IS NULL AND ps.active=TRUE AND ps.validation_status='VALID' ORDER BY e.episode_number`, job.SeasonID)
	if err != nil {
		return application.IntroDetectionJob{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var episode application.IntroDetectionEpisode
		var encrypted []byte
		if err := rows.Scan(&episode.ID, &episode.Source.ID, &encrypted, &episode.Source.Type, &episode.Source.Enabled, &episode.Source.Priority); err != nil {
			return application.IntroDetectionJob{}, err
		}
		episode.Source.URL, err = repository.cipher.Decrypt(encrypted)
		if err != nil {
			return application.IntroDetectionJob{}, fmt.Errorf("decrypt episode source: %w", err)
		}
		job.Episodes = append(job.Episodes, episode)
	}
	return job, rows.Err()
}

func (repository Repository) UpdateIntroDetectionProgress(ctx context.Context, seasonID string, progress application.IntroDetectionProgress) error {
	_, err := repository.database.Exec(ctx, `UPDATE intro_detection_jobs SET status=$2,stage=$3,progress_percent=$4,episodes_total=$5,episodes_completed=$6,eligible_episode_count=$7,current_episode_id=NULLIF($8,'')::uuid,windows_total=$9,windows_completed=$10,result_code=NULLIF($11,''),result_message=NULLIF($12,''),updated_at=now() WHERE season_id=$1`, seasonID, progress.Status, progress.Stage, progress.ProgressPercent, progress.EpisodesTotal, progress.EpisodesCompleted, progress.EligibleEpisodeCount, progress.CurrentEpisodeID, progress.WindowsTotal, progress.WindowsCompleted, progress.ResultCode, progress.ResultMessage)
	return err
}

func (repository Repository) GetIntroDetectionProgress(ctx context.Context, seasonID string) (application.IntroDetectionProgress, error) {
	var progress application.IntroDetectionProgress
	err := repository.database.QueryRow(ctx, `SELECT status,stage,progress_percent,episodes_total,episodes_completed,eligible_episode_count,run_id::text,COALESCE(current_episode_id::text,''),windows_total,windows_completed,COALESCE(result_code,''),COALESCE(result_message,''),updated_at FROM intro_detection_jobs WHERE season_id=$1`, seasonID).Scan(&progress.Status, &progress.Stage, &progress.ProgressPercent, &progress.EpisodesTotal, &progress.EpisodesCompleted, &progress.EligibleEpisodeCount, &progress.RunID, &progress.CurrentEpisodeID, &progress.WindowsTotal, &progress.WindowsCompleted, &progress.ResultCode, &progress.ResultMessage, &progress.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.IntroDetectionProgress{Status: "IDLE", Stage: "IDLE"}, nil
	}
	return progress, err
}

func (repository Repository) CompleteSeasonDetection(ctx context.Context, seasonID string, result domain.SeasonDetectionResult) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `DELETE FROM episode_detection_evidence WHERE episode_id IN (SELECT id FROM episodes WHERE season_id=$1) AND (algorithm_version IN ('intro-v3-foundation','intro-v3-segment-map') OR algorithm_version LIKE 'intro-v4-%')`, seasonID); err != nil {
		return fmt.Errorf("clear previous detection evidence: %w", err)
	}
	if _, err = tx.Exec(ctx, `UPDATE episodes SET intro_start_seconds=CASE WHEN intro_detection_method='AUTOMATIC' THEN 0 ELSE intro_start_seconds END,intro_end_seconds=CASE WHEN intro_detection_method='AUTOMATIC' THEN 0 ELSE intro_end_seconds END,intro_detection_status='NOT_FOUND',intro_detection_confidence=NULL,intro_suggested_start_seconds=NULL,intro_suggested_end_seconds=NULL,intro_detected_at=now(),intro_algorithm_version='intro-v3-foundation' WHERE season_id=$1 AND intro_detection_method<>'MANUAL'`, seasonID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE episodes SET credits_start_seconds=CASE WHEN credits_detection_method='AUTOMATIC' THEN NULL ELSE credits_start_seconds END,credits_detection_status='NOT_FOUND',credits_detection_confidence=NULL,credits_suggested_start_seconds=NULL,credits_detected_at=now(),credits_algorithm_version='intro-v3-foundation' WHERE season_id=$1 AND credits_detection_method<>'MANUAL'`, seasonID); err != nil {
		return err
	}
	for _, evidence := range result.Evidence {
		scope := evidence.Scope
		if scope == "" {
			scope = domain.DetectionScopeSeasonConsensus
		}
		explanation, marshalErr := json.Marshal(evidence.Explanation)
		if marshalErr != nil {
			return fmt.Errorf("encode detection evidence: %w", marshalErr)
		}
		if _, err = tx.Exec(ctx, `INSERT INTO episode_detection_evidence(episode_id,kind,algorithm_version,scope,start_seconds,end_seconds,raw_start_seconds,raw_end_seconds,audio_score,visual_score,scene_score,text_score,coverage_score,position_score,confidence,support_count,compared_count,class,explanation) VALUES($1,$2,$3,$4,$5,$6,NULLIF($7,0),NULLIF($8,0),$9,NULLIF($10,0),NULLIF($11,0),NULLIF($12,0),$13,$14,$15,GREATEST($16,1),GREATEST($17,1),$18,$19) ON CONFLICT(episode_id,kind,algorithm_version) DO UPDATE SET scope=EXCLUDED.scope,start_seconds=EXCLUDED.start_seconds,end_seconds=EXCLUDED.end_seconds,raw_start_seconds=EXCLUDED.raw_start_seconds,raw_end_seconds=EXCLUDED.raw_end_seconds,audio_score=EXCLUDED.audio_score,visual_score=EXCLUDED.visual_score,scene_score=EXCLUDED.scene_score,text_score=EXCLUDED.text_score,coverage_score=EXCLUDED.coverage_score,position_score=EXCLUDED.position_score,confidence=EXCLUDED.confidence,support_count=EXCLUDED.support_count,compared_count=EXCLUDED.compared_count,class=EXCLUDED.class,explanation=EXCLUDED.explanation,created_at=now()`, evidence.EpisodeID, evidence.Kind, evidence.AlgorithmVersion, scope, evidence.StartSeconds, evidence.EndSeconds, evidence.RawStartSeconds, evidence.RawEndSeconds, evidence.AudioScore, evidence.VisualScore, evidence.SceneScore, evidence.TextScore, evidence.CoverageScore, evidence.PositionScore, evidence.Confidence, evidence.SupportCount, evidence.ComparedCount, evidence.Class, explanation); err != nil {
			return fmt.Errorf("save detection evidence: %w", err)
		}
		decision := domain.DecideDetection(evidence, result.EligibleEpisodes)
		if strings.HasPrefix(evidence.AlgorithmVersion, "intro-v4-") {
			decision = domain.DecideCandidate(domain.DetectionCandidate{
				EpisodeID: evidence.EpisodeID, Kind: evidence.Kind, Scope: evidence.Scope,
				StartSeconds: evidence.StartSeconds, EndSeconds: evidence.EndSeconds,
				AudioScore: evidence.AudioScore, VisualScore: evidence.VisualScore,
				CoverageScore: evidence.CoverageScore, PositionScore: evidence.PositionScore,
				Confidence: evidence.Confidence, SupportCount: evidence.SupportCount, ComparedCount: evidence.ComparedCount,
			}, domain.CandidateDecisionPolicy{AutoApplyEnabled: result.AutoApplyEnabled, RequireVisual: true})
		}
		if !result.AutoApplyEnabled && decision == domain.DecisionAutoApply {
			decision = domain.DecisionReview
		}
		switch evidence.Kind {
		case domain.DetectionCredits:
			switch decision {
			case domain.DecisionAutoApply:
				_, err = tx.Exec(ctx, `UPDATE episodes SET credits_start_seconds=$2,credits_detection_method='AUTOMATIC',credits_detection_status='DETECTED',credits_detection_confidence=$3,credits_suggested_start_seconds=NULL,credits_detected_at=now(),credits_algorithm_version=$4 WHERE id=$1 AND credits_detection_method<>'MANUAL'`, evidence.EpisodeID, evidence.StartSeconds, evidence.Confidence, evidence.AlgorithmVersion)
			case domain.DecisionReview:
				_, err = tx.Exec(ctx, `UPDATE episodes SET credits_detection_status='REVIEW',credits_detection_confidence=$3,credits_suggested_start_seconds=$2,credits_detected_at=now(),credits_algorithm_version=$4 WHERE id=$1 AND credits_detection_method<>'MANUAL'`, evidence.EpisodeID, evidence.StartSeconds, evidence.Confidence, evidence.AlgorithmVersion)
			}
		case domain.DetectionIntro:
			switch decision {
			case domain.DecisionAutoApply:
				_, err = tx.Exec(ctx, `UPDATE episodes SET intro_start_seconds=$2,intro_end_seconds=$3,intro_detection_method='AUTOMATIC',intro_detection_status='DETECTED',intro_detection_confidence=$4,intro_suggested_start_seconds=NULL,intro_suggested_end_seconds=NULL,intro_detected_at=now(),intro_algorithm_version=$5 WHERE id=$1 AND intro_detection_method<>'MANUAL'`, evidence.EpisodeID, evidence.StartSeconds, evidence.EndSeconds, evidence.Confidence, evidence.AlgorithmVersion)
			case domain.DecisionReview:
				_, err = tx.Exec(ctx, `UPDATE episodes SET intro_detection_status='REVIEW',intro_detection_confidence=$4,intro_suggested_start_seconds=$2,intro_suggested_end_seconds=$3,intro_detected_at=now(),intro_algorithm_version=$5 WHERE id=$1 AND intro_detection_method<>'MANUAL'`, evidence.EpisodeID, evidence.StartSeconds, evidence.EndSeconds, evidence.Confidence, evidence.AlgorithmVersion)
			}
		case domain.DetectionPostCredits:
			// Post-credit evidence is retained for review but never changes the
			// existing player marker until the product has a dedicated action.
		}
		if err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `
		INSERT INTO marker_analysis_jobs(episode_id,status,stage,progress_percent,run_id,requested_at,next_attempt_at,updated_at)
		SELECT id,'PENDING','QUEUED',0,gen_random_uuid(),now(),now(),now()
		FROM episodes WHERE season_id=$1 AND archived_at IS NULL
		ON CONFLICT(episode_id) WHERE episode_id IS NOT NULL DO UPDATE SET
			run_id=gen_random_uuid(),status='PENDING',stage='QUEUED',progress_percent=0,
			source_fingerprint='',current_message='',safe_error=NULL,attempts=0,
			requested_at=now(),next_attempt_at=now(),started_at=NULL,completed_at=NULL,updated_at=now()
		WHERE marker_analysis_jobs.status <> 'RUNNING'`, seasonID); err != nil {
		return fmt.Errorf("queue V5 marker analysis: %w", err)
	}
	if _, err = tx.Exec(ctx, `UPDATE intro_detection_jobs SET status='COMPLETED',stage='COMPLETED',progress_percent=100,completed_at=now(),last_error=NULL,updated_at=now() WHERE season_id=$1`, seasonID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (repository Repository) FailIntroDetection(ctx context.Context, seasonID string, _ error) error {
	_, err := repository.database.Exec(ctx, `UPDATE intro_detection_jobs SET status='FAILED',stage='FAILED',next_attempt_at=now()+CASE WHEN attempts>=3 THEN interval '2 hours' ELSE interval '15 minutes' END,last_error='intro analysis failed',result_code='FAILED',result_message='No se pudo completar el análisis.',updated_at=now() WHERE season_id=$1`, seasonID)
	if err == nil {
		_, err = repository.database.Exec(ctx, `UPDATE episodes SET intro_detection_status=CASE WHEN intro_detection_method<>'MANUAL' THEN 'FAILED' ELSE intro_detection_status END,credits_detection_status=CASE WHEN credits_detection_method<>'MANUAL' THEN 'FAILED' ELSE credits_detection_status END WHERE season_id=$1`, seasonID)
	}
	return err
}

func (repository Repository) WriteAudit(ctx context.Context, audit application.AuditEntry) error {
	_, err := repository.database.Exec(ctx, `
		INSERT INTO admin_audit_logs(admin_user_id, action, resource_type, resource_id, request_id, details)
		VALUES ($1, $2, $3, $4, $5, $6)`, audit.AdminID, audit.Action, audit.EntityType, audit.EntityID, audit.RequestID, audit.Metadata)
	if err != nil {
		return fmt.Errorf("write admin audit: %w", err)
	}
	return nil
}

func (repository Repository) GetPlaybackSource(ctx context.Context, entityType, entityID string) (application.PlaybackSource, error) {
	query, err := entitySourceQuery(entityType, "ps.id::text,COALESCE(ps.pending_source_url_encrypted,ps.source_url_encrypted),COALESCE(ps.pending_source_type,ps.source_type),ps.active,ps.priority,ps.source_revision,ps.preparation_status")
	if err != nil {
		return application.PlaybackSource{}, err
	}
	var item application.PlaybackSource
	var encrypted []byte
	if err := repository.database.QueryRow(ctx, query, entityID).Scan(&item.ID, &encrypted, &item.Type, &item.Enabled, &item.Priority, &item.Revision, &item.PreparationState); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return application.PlaybackSource{}, nil
		}
		return application.PlaybackSource{}, fmt.Errorf("get playback source: %w", err)
	}
	item.URL, err = repository.cipher.Decrypt(encrypted)
	if err != nil {
		return application.PlaybackSource{}, fmt.Errorf("decrypt playback source: %w", err)
	}
	return item, nil
}

func (repository Repository) PlaybackSourceStatus(ctx context.Context, entityType, entityID string) (string, error) {
	query, err := entitySourceQuery(entityType, "ps.validation_status")
	if err != nil {
		return "", err
	}
	var status string
	if err := repository.database.QueryRow(ctx, query, entityID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "MISSING", nil
		}
		return "", fmt.Errorf("get source status: %w", err)
	}
	return status, nil
}

func (repository Repository) UpdatePlaybackSourceValidation(ctx context.Context, sourceID string, result application.SourceValidation) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `UPDATE playback_sources SET validation_status=$2,validation_http_status=NULLIF($3,0),validation_latency_ms=NULLIF($4,0),last_validated_at=now(),updated_at=now() WHERE id=$1`, sourceID, result.Status, result.HTTPStatus, result.LatencyMS)
	if err != nil {
		return fmt.Errorf("update source validation: %w", err)
	}
	if result.Status == "VALID" {
		if _, err = tx.Exec(ctx, `INSERT INTO intro_detection_jobs(season_id,status,next_attempt_at,requested_at) SELECT season_id,'PENDING',now(),now() FROM episodes WHERE playback_source_id=$1 ON CONFLICT(season_id) DO UPDATE SET status='PENDING',next_attempt_at=now(),requested_at=now(),completed_at=NULL,last_error=NULL`, sourceID); err != nil {
			return fmt.Errorf("queue validated episode intro detection: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func playbackSourceContentUpdateSQL(table string, isAttach bool) string {
	if table == "episodes" {
		if isAttach {
			return `UPDATE episodes SET playback_source_id=$2,published=FALSE WHERE id=$1`
		}
		return `UPDATE episodes SET published=FALSE WHERE id=$1`
	}
	if isAttach {
		return `UPDATE ` + table + ` SET playback_source_id=$2,published=FALSE,updated_at=now() WHERE id=$1`
	}
	return `UPDATE ` + table + ` SET published=FALSE,updated_at=now() WHERE id=$1`
}

func (repository Repository) ReplacePlaybackSource(ctx context.Context, entityType, entityID string, item application.PlaybackSource) error {
	encryptedURL, err := repository.cipher.Encrypt(item.URL)
	if err != nil {
		return fmt.Errorf("encrypt playback source: %w", err)
	}
	parsed, err := url.Parse(item.URL)
	if err != nil {
		return fmt.Errorf("parse playback source: %w", err)
	}
	table := map[string]string{"MOVIE": "movies", "CHANNEL": "channels", "EPISODE": "episodes"}[entityType]
	if table == "" {
		return errors.New("unsupported playback entity")
	}
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if strings.TrimSpace(item.ID) == "" {
		var sourceID string
		if err := tx.QueryRow(ctx, `INSERT INTO playback_sources(source_type,source_url_encrypted,source_host,active,validation_status,priority) VALUES($1,$2,$3,TRUE,'PENDING',0) RETURNING id::text`, item.Type, encryptedURL, parsed.Hostname()).Scan(&sourceID); err != nil {
			return fmt.Errorf("create playback source: %w", err)
		}
		if _, err := tx.Exec(ctx, playbackSourceContentUpdateSQL(table, true), entityID, sourceID); err != nil {
			return fmt.Errorf("attach playback source: %w", err)
		}
	} else if entityType == "MOVIE" || entityType == "EPISODE" {
		if _, err := tx.Exec(ctx, `UPDATE playback_sources SET pending_source_url_encrypted=$3,pending_source_type=$2,source_revision=source_revision+1,preparation_status='PENDING',preparation_error=NULL,updated_at=now() WHERE id=$1`, item.ID, item.Type, encryptedURL); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `UPDATE playback_sources SET source_type=$2,source_url_encrypted=$3,source_host=$4,active=$5,validation_status='PENDING',validation_http_status=NULL,validation_latency_ms=NULL,last_validated_at=NULL,updated_at=now() WHERE id=$1`, item.ID, item.Type, encryptedURL, parsed.Hostname(), item.Enabled); err != nil {
			return fmt.Errorf("replace playback source: %w", err)
		}
		if _, err := tx.Exec(ctx, playbackSourceContentUpdateSQL(table, false), entityID); err != nil {
			return fmt.Errorf("unpublish content after source replacement: %w", err)
		}
	}
	if entityType == "EPISODE" {
		if _, err := tx.Exec(ctx, `UPDATE episodes SET intro_start_seconds=CASE WHEN intro_detection_method='MANUAL' THEN intro_start_seconds ELSE 0 END,intro_end_seconds=CASE WHEN intro_detection_method='MANUAL' THEN intro_end_seconds ELSE 0 END,intro_detection_status=CASE WHEN intro_detection_method='MANUAL' THEN intro_detection_status ELSE 'PENDING' END,intro_detection_confidence=NULL,intro_suggested_start_seconds=NULL,intro_suggested_end_seconds=NULL,credits_start_seconds=CASE WHEN credits_detection_method='MANUAL' THEN credits_start_seconds ELSE 0 END,credits_detection_status=CASE WHEN credits_detection_method='MANUAL' THEN credits_detection_status ELSE 'PENDING' END,credits_detection_confidence=NULL,credits_suggested_start_seconds=NULL WHERE id=$1`, entityID); err != nil {
			return fmt.Errorf("reset episode intro detection: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (repository Repository) ArtworkPresence(ctx context.Context, entityType, entityID string) (bool, error) {
	var query string
	switch entityType {
	case "MOVIE":
		query = `SELECT EXISTS(SELECT 1 FROM movies WHERE id=$1 AND COALESCE(NULLIF(BTRIM(artwork_url),''),NULLIF(BTRIM(poster_url),'')) IS NOT NULL)`
	case "EPISODE":
		query = `SELECT EXISTS(SELECT 1 FROM episodes WHERE id=$1 AND COALESCE(NULLIF(BTRIM(artwork_url),''),NULLIF(BTRIM(thumbnail_url),'')) IS NOT NULL)`
	default:
		return false, errors.New("unsupported artwork entity")
	}
	var present bool
	if err := repository.database.QueryRow(ctx, query, entityID).Scan(&present); err != nil {
		return false, fmt.Errorf("check artwork presence: %w", err)
	}
	return present, nil
}

func (repository Repository) SetArtworkIfMissing(ctx context.Context, entityType, entityID, artworkURL string) (bool, error) {
	switch entityType {
	case "MOVIE":
		tag, err := repository.database.Exec(ctx, `
			UPDATE movies SET artwork_url=$2,updated_at=now()
			WHERE id=$1
			  AND COALESCE(NULLIF(BTRIM(artwork_url),''),NULLIF(BTRIM(poster_url),'')) IS NULL`, entityID, artworkURL)
		if err != nil {
			return false, fmt.Errorf("set missing artwork URL: %w", err)
		}
		return tag.RowsAffected() == 1, nil
	case "EPISODE":
		tag, err := repository.database.Exec(ctx, `
			UPDATE episodes SET artwork_url=$2,thumbnail_url=$2
			WHERE id=$1
			  AND COALESCE(NULLIF(BTRIM(artwork_url),''),NULLIF(BTRIM(thumbnail_url),'')) IS NULL`, entityID, artworkURL)
		if err != nil {
			return false, fmt.Errorf("set missing artwork URL: %w", err)
		}
		stored := tag.RowsAffected() == 1
		if !stored {
			return false, nil
		}
		if _, err := repository.database.Exec(ctx, `
			UPDATE series SET backdrop_url=$2,updated_at=now()
			WHERE (backdrop_url IS NULL OR BTRIM(backdrop_url)='')
			  AND id=(SELECT sn.series_id FROM episodes e JOIN seasons sn ON sn.id=e.season_id WHERE e.id=$1)`, entityID, artworkURL); err != nil {
			return false, fmt.Errorf("fill series backdrop: %w", err)
		}
		return true, nil
	default:
		return false, errors.New("unsupported artwork entity")
	}
}

func (repository Repository) UpdateArtworkURL(ctx context.Context, entityType, entityID, artworkURL string) error {
	table := map[string]string{"MOVIE": "movies", "CHANNEL": "channels", "EPISODE": "episodes"}[entityType]
	if table == "" {
		return errors.New("unsupported artwork entity")
	}
	if entityType == "EPISODE" {
		_, err := repository.database.Exec(ctx, `
			UPDATE episodes SET artwork_url=$2, thumbnail_url=COALESCE(NULLIF(BTRIM(COALESCE(thumbnail_url,'')), ''), $2) WHERE id=$1`, entityID, artworkURL)
		if err != nil {
			return fmt.Errorf("update artwork URL: %w", err)
		}
		_, err = repository.database.Exec(ctx, `
			UPDATE series SET backdrop_url=$2, updated_at=now()
			WHERE (backdrop_url IS NULL OR BTRIM(backdrop_url)='')
			  AND id=(SELECT sn.series_id FROM episodes e JOIN seasons sn ON sn.id=e.season_id WHERE e.id=$1)`, entityID, artworkURL)
		if err != nil {
			return fmt.Errorf("fill series backdrop: %w", err)
		}
		return nil
	}
	if entityType == "CHANNEL" {
		_, err := repository.database.Exec(ctx, `UPDATE channels SET artwork_url=$2,locked_artwork_url=$3,updated_at=now() WHERE id=$1`, entityID, artworkURL, lockedChannelArtworkURL(entityID))
		if err != nil {
			return fmt.Errorf("update channel artwork URL: %w", err)
		}
		return nil
	}
	_, err := repository.database.Exec(ctx, `UPDATE `+table+` SET artwork_url=$2,updated_at=now() WHERE id=$1`, entityID, artworkURL)
	if err != nil {
		return fmt.Errorf("update artwork URL: %w", err)
	}
	return nil
}

func (repository Repository) SavePreviewThumbnails(ctx context.Context, entityType, entityID string, preview application.PreviewThumbnails) error {
	_, err := repository.database.Exec(ctx, `
		INSERT INTO content_preview_thumbnails(content_type,content_id,vtt_url,interval_seconds,tile_width,tile_height,updated_at)
		VALUES($1,$2,$3,$4,$5,$6,now())
		ON CONFLICT(content_type,content_id) DO UPDATE SET
			vtt_url=EXCLUDED.vtt_url,
			interval_seconds=EXCLUDED.interval_seconds,
			tile_width=EXCLUDED.tile_width,
			tile_height=EXCLUDED.tile_height,
			updated_at=now()`, entityType, entityID, preview.VTTURL, preview.IntervalSeconds, preview.TileWidth, preview.TileHeight)
	if err != nil {
		return fmt.Errorf("save preview thumbnails: %w", err)
	}
	return nil
}

func (repository Repository) QueueMediaProcessing(ctx context.Context, entityType, entityID string, jobTypes ...string) error {
	for _, jobType := range jobTypes {
		_, err := repository.database.Exec(ctx, `
			INSERT INTO media_processing_jobs(entity_type,entity_id,job_type)
			VALUES($1,$2,$3)
			ON CONFLICT(entity_type,entity_id,job_type) DO UPDATE SET
				status='PENDING',progress_percent=0,stage='QUEUED',safe_error=NULL,
				attempts=0,requested_at=now(),next_attempt_at=now(),started_at=NULL,completed_at=NULL,updated_at=now()`,
			strings.ToUpper(entityType), entityID, jobType)
		if err != nil {
			return fmt.Errorf("queue media processing: %w", err)
		}
	}
	return nil
}

func (repository Repository) ClaimMediaProcessing(ctx context.Context, limit int) ([]application.MediaProcessingJob, error) {
	rows, err := repository.database.Query(ctx, `
		WITH due AS (
			SELECT id FROM media_processing_jobs
			WHERE job_type<>'VOD_PREPARE' AND ((status IN ('PENDING','FAILED') AND attempts<3 AND next_attempt_at<=now())
			   OR (status='RUNNING' AND started_at<now()-interval '45 minutes'))
			ORDER BY requested_at
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		)
		UPDATE media_processing_jobs j SET
			status='RUNNING',stage='PREPARING',progress_percent=1,safe_error=NULL,
			attempts=attempts+1,started_at=now(),completed_at=NULL,updated_at=now()
		FROM due WHERE j.id=due.id
		RETURNING j.id::text,j.entity_type,j.entity_id::text,j.job_type,j.status,
			j.progress_percent,j.stage,COALESCE(j.safe_error,''),j.attempts,j.requested_at,j.started_at,j.completed_at`, limit)
	if err != nil {
		return nil, fmt.Errorf("claim media processing: %w", err)
	}
	defer rows.Close()
	jobs := make([]application.MediaProcessingJob, 0, limit)
	for rows.Next() {
		var job application.MediaProcessingJob
		if err := rows.Scan(&job.ID, &job.EntityType, &job.EntityID, &job.JobType, &job.Status,
			&job.ProgressPercent, &job.Stage, &job.SafeError, &job.Attempts, &job.RequestedAt, &job.StartedAt, &job.CompletedAt); err != nil {
			return nil, fmt.Errorf("scan media processing: %w", err)
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (repository Repository) UpdateMediaProcessingProgress(ctx context.Context, id string, percent int, stage string) error {
	_, err := repository.database.Exec(ctx, `UPDATE media_processing_jobs SET progress_percent=GREATEST(progress_percent,$2),stage=$3,updated_at=now() WHERE id=$1 AND status='RUNNING'`, id, percent, stage)
	return err
}

func (repository Repository) CompleteMediaProcessing(ctx context.Context, id string) error {
	_, err := repository.database.Exec(ctx, `UPDATE media_processing_jobs SET status='COMPLETED',progress_percent=100,stage='COMPLETED',safe_error=NULL,completed_at=now(),updated_at=now() WHERE id=$1`, id)
	return err
}

func (repository Repository) FailMediaProcessing(ctx context.Context, id, safeError string) error {
	_, err := repository.database.Exec(ctx, `UPDATE media_processing_jobs SET status='FAILED',stage='FAILED',safe_error=$2,next_attempt_at=now()+interval '5 minutes',completed_at=now(),updated_at=now() WHERE id=$1`, id, safeError)
	return err
}

func (repository Repository) ListMediaProcessing(ctx context.Context, entityType, entityID string) ([]application.MediaProcessingJob, error) {
	rows, err := repository.database.Query(ctx, `SELECT j.id::text,j.entity_type,j.entity_id::text,j.job_type,j.status,j.progress_percent,j.stage,COALESCE(j.safe_error,''),j.attempts,j.requested_at,j.started_at,j.completed_at,COALESCE(j.vod_revision::text,''),COALESCE(ps.pending_source_type,ps.input_format,ps.source_type,''),COALESCE(ps.playback_format,''),COALESCE(ps.preparation_status,'') FROM media_processing_jobs j LEFT JOIN playback_sources ps ON ps.id=j.vod_source_id WHERE j.entity_type=$1 AND j.entity_id=$2 ORDER BY j.job_type`, strings.ToUpper(entityType), entityID)
	if err != nil {
		return nil, fmt.Errorf("list media processing: %w", err)
	}
	defer rows.Close()
	jobs := []application.MediaProcessingJob{}
	for rows.Next() {
		var job application.MediaProcessingJob
		if err := rows.Scan(&job.ID, &job.EntityType, &job.EntityID, &job.JobType, &job.Status, &job.ProgressPercent, &job.Stage, &job.SafeError, &job.Attempts, &job.RequestedAt, &job.StartedAt, &job.CompletedAt, &job.SourceRevision, &job.InputFormat, &job.PlaybackFormat, &job.PreparationStatus); err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (repository Repository) ArchiveContent(ctx context.Context, entityType, entityID string) error {
	statement := map[string]string{
		"MOVIE":    `UPDATE movies SET published=FALSE,archived_at=now(),updated_at=now() WHERE id=$1`,
		"CHANNEL":  `UPDATE channels SET published=FALSE,active=FALSE,archived_at=now(),updated_at=now() WHERE id=$1`,
		"CATEGORY": `UPDATE categories SET published=FALSE,archived_at=now(),updated_at=now() WHERE id=$1`,
		"SERIES":   `UPDATE series SET published=FALSE,archived_at=now(),updated_at=now() WHERE id=$1`,
		"SEASON":   `UPDATE seasons SET archived_at=now() WHERE id=$1`,
		"EPISODE":  `UPDATE episodes SET published=FALSE,archived_at=now() WHERE id=$1`,
	}[entityType]
	if statement == "" {
		return errors.New("unsupported archive entity")
	}
	result, err := repository.database.Exec(ctx, statement, entityID)
	if err != nil {
		return fmt.Errorf("archive content: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errors.New("content not found")
	}
	return nil
}

func (repository Repository) DeleteMovie(ctx context.Context, id string) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `DELETE FROM favorites WHERE content_type='MOVIE' AND content_id=$1`, id); err != nil {
		return fmt.Errorf("delete movie favorites: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM playback_progress WHERE content_type='MOVIE' AND content_id=$1`, id); err != nil {
		return fmt.Errorf("delete movie progress: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM media_processing_jobs WHERE entity_type='MOVIE' AND entity_id=$1`, id); err != nil {
		return fmt.Errorf("delete movie processing: %w", err)
	}
	var sourceID *string
	if err = tx.QueryRow(ctx, `DELETE FROM movies WHERE id=$1 RETURNING playback_source_id::text`, id).Scan(&sourceID); err != nil {
		return fmt.Errorf("delete movie: %w", err)
	}
	if sourceID != nil {
		if _, err = tx.Exec(ctx, `DELETE FROM playback_sources WHERE id=$1`, *sourceID); err != nil {
			return fmt.Errorf("delete movie source: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (repository Repository) DeleteContent(ctx context.Context, entityType, id string) error {
	switch strings.ToUpper(entityType) {
	case "CHANNEL":
		return repository.deleteChannel(ctx, id)
	case "CATEGORY":
		return repository.deleteCategory(ctx, id)
	case "SERIES":
		return repository.deleteSeries(ctx, id)
	case "SEASON":
		return repository.deleteSeason(ctx, id)
	case "EPISODE":
		return repository.deleteEpisode(ctx, id)
	default:
		return application.ErrUnsupportedContentType
	}
}

func (repository Repository) deleteChannel(ctx context.Context, id string) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var sourceID *string
	if err = tx.QueryRow(ctx, `SELECT playback_source_id::text FROM channels WHERE id=$1`, id).Scan(&sourceID); err != nil {
		return fmt.Errorf("find channel for delete: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM favorites WHERE content_type='CHANNEL' AND content_id=$1`, id); err != nil {
		return fmt.Errorf("delete channel favorites: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM media_processing_jobs WHERE entity_id=$1`, id); err != nil {
		return fmt.Errorf("delete channel processing jobs: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM channels WHERE id=$1`, id); err != nil {
		return fmt.Errorf("delete channel: %w", err)
	}
	if sourceID != nil {
		if _, err = tx.Exec(ctx, `DELETE FROM playback_sources WHERE id=$1`, *sourceID); err != nil {
			return fmt.Errorf("delete channel source: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (repository Repository) deleteCategory(ctx context.Context, id string) error {
	var channels int
	if err := repository.database.QueryRow(ctx, `SELECT count(*) FROM channels WHERE category_id=$1`, id).Scan(&channels); err != nil {
		return fmt.Errorf("count category channels: %w", err)
	}
	if channels > 0 {
		return application.ErrContentInUse
	}
	result, err := repository.database.Exec(ctx, `DELETE FROM categories WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errors.New("category not found")
	}
	return nil
}

func (repository Repository) deleteSeries(ctx context.Context, id string) error {
	return repository.deleteEpisodeTree(ctx, "SERIES", id)
}

func (repository Repository) deleteSeason(ctx context.Context, id string) error {
	return repository.deleteEpisodeTree(ctx, "SEASON", id)
}

func (repository Repository) deleteEpisodeTree(ctx context.Context, entityType, id string) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	condition := `e.season_id IN (SELECT id FROM seasons WHERE series_id=$1)`
	deleteEntity := `DELETE FROM series WHERE id=$1`
	if entityType == "SEASON" {
		condition = `e.season_id=$1`
		deleteEntity = `DELETE FROM seasons WHERE id=$1`
	} else if _, err = tx.Exec(ctx, `DELETE FROM favorites WHERE content_type='SERIES' AND content_id=$1`, id); err != nil {
		return fmt.Errorf("delete series favorites: %w", err)
	}
	rows, err := tx.Query(ctx, `SELECT e.playback_source_id::text FROM episodes e WHERE `+condition+` AND e.playback_source_id IS NOT NULL`, id)
	if err != nil {
		return fmt.Errorf("list episode sources: %w", err)
	}
	var sourceIDs []string
	for rows.Next() {
		var sourceID string
		if err = rows.Scan(&sourceID); err != nil {
			rows.Close()
			return fmt.Errorf("scan episode source: %w", err)
		}
		sourceIDs = append(sourceIDs, sourceID)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return fmt.Errorf("list episode sources: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM playback_progress WHERE content_type='EPISODE' AND content_id IN (SELECT e.id FROM episodes e WHERE `+condition+`)`, id); err != nil {
		return fmt.Errorf("delete episode progress: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM media_processing_jobs WHERE entity_type='EPISODE' AND entity_id IN (SELECT e.id FROM episodes e WHERE `+condition+`)`, id); err != nil {
		return fmt.Errorf("delete episode processing: %w", err)
	}
	result, err := tx.Exec(ctx, deleteEntity, id)
	if err != nil {
		return fmt.Errorf("delete %s: %w", strings.ToLower(entityType), err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("%s not found", strings.ToLower(entityType))
	}
	for _, sourceID := range sourceIDs {
		if _, err = tx.Exec(ctx, `DELETE FROM playback_sources WHERE id=$1`, sourceID); err != nil {
			return fmt.Errorf("delete episode source: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (repository Repository) deleteEpisode(ctx context.Context, id string) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var sourceID *string
	if err = tx.QueryRow(ctx, `SELECT playback_source_id::text FROM episodes WHERE id=$1`, id).Scan(&sourceID); err != nil {
		return fmt.Errorf("find episode for delete: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM playback_progress WHERE content_type='EPISODE' AND content_id=$1`, id); err != nil {
		return fmt.Errorf("delete episode progress: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM media_processing_jobs WHERE entity_type='EPISODE' AND entity_id=$1`, id); err != nil {
		return fmt.Errorf("delete episode processing: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM episodes WHERE id=$1`, id); err != nil {
		return fmt.Errorf("delete episode: %w", err)
	}
	if sourceID != nil {
		if _, err = tx.Exec(ctx, `DELETE FROM playback_sources WHERE id=$1`, *sourceID); err != nil {
			return fmt.Errorf("delete episode source: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func entitySourceQuery(entityType, fields string) (string, error) {
	switch strings.ToUpper(entityType) {
	case "MOVIE":
		return "SELECT " + fields + " FROM movies e JOIN playback_sources ps ON ps.id=e.playback_source_id WHERE e.id=$1", nil
	case "CHANNEL":
		return "SELECT " + fields + " FROM channels e JOIN playback_sources ps ON ps.id=e.playback_source_id WHERE e.id=$1", nil
	case "EPISODE":
		return "SELECT " + fields + " FROM episodes e JOIN playback_sources ps ON ps.id=e.playback_source_id WHERE e.id=$1", nil
	default:
		return "", errors.New("unsupported source entity")
	}
}

func defaultAgeRating(value string) string {
	if strings.TrimSpace(value) == "" {
		return "ATP"
	}
	return value
}

func slugify(value string) string {
	parts := strings.Fields(strings.ToLower(value))
	base := strings.Join(parts, "-")
	return strings.Trim(base, "-") + "-" + uuid.NewString()[:8]
}
