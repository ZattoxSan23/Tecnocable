package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
)

func (repository Repository) ListMovies(ctx context.Context, query application.Query) ([]domain.Movie, error) {
	sql := movieQuery + ` ORDER BY m.featured DESC, m.priority DESC, m.title, m.id`
	args := []any{query.ProfileID, query.CustomerRef, query.AdultAccess.Allowed}
	if query.Limit > 0 {
		sql = movieQuery + ` AND ($4 = '' OR strpos(lower(m.title), lower($4)) > 0 OR strpos(lower(COALESCE(m.original_title, '')), lower($4)) > 0)
			AND ($5 = '' OR EXISTS (SELECT 1 FROM unnest(m.genres) genre WHERE lower(btrim(genre)) = lower($5)))
			ORDER BY CASE WHEN lower(m.title) = lower($4) OR lower(m.original_title) = lower($4) THEN 0 WHEN strpos(lower(m.title), lower($4)) = 1 OR strpos(lower(COALESCE(m.original_title, '')), lower($4)) = 1 THEN 1 ELSE 2 END,
			m.featured DESC, m.priority DESC, m.title, m.id LIMIT $6 OFFSET $7`
		args = append(args, query.Search, query.Genre, query.Limit+1, query.Offset)
	}
	rows, err := repository.database.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list authorized movies: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Movie, 0)
	for rows.Next() {
		movie, err := scanMovie(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, movie)
	}
	return items, rows.Err()
}

func (repository Repository) GetMovie(ctx context.Context, query application.Query, movieID string) (domain.Movie, error) {
	movie, err := scanMovie(repository.database.QueryRow(ctx, movieQuery+` AND m.id = $4`, query.ProfileID, query.CustomerRef, query.AdultAccess.Allowed, movieID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Movie{}, ErrChannelNotFound
	}
	return movie, err
}

func (repository Repository) ListTopMovies(ctx context.Context, query application.Query, limit int) ([]domain.RankedMovie, error) {
	rows, err := repository.database.Query(ctx, `SELECT `+movieFields+`, stats.qualified_view_count
		FROM movies m
		JOIN playback_sources ps ON ps.id = m.playback_source_id
		JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
		JOIN movie_view_stats stats ON stats.movie_id = m.id
		WHERE `+movieEligibility+`
		  AND stats.qualified_view_count > 0
		ORDER BY stats.qualified_view_count DESC, stats.last_qualified_view_at DESC, m.id ASC
		LIMIT $4`, query.ProfileID, query.CustomerRef, query.AdultAccess.Allowed, limit)
	if err != nil {
		return nil, fmt.Errorf("list authorized top movies: %w", err)
	}
	defer rows.Close()
	items := make([]domain.RankedMovie, 0)
	for rows.Next() {
		var item domain.RankedMovie
		if err := scanMovieWithViewCount(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate authorized top movies: %w", err)
	}
	return items, nil
}

const movieFields = `m.id::text, COALESCE(m.imdb_id, ''), m.title, COALESCE(m.original_title, ''), COALESCE(m.synopsis, ''),
		COALESCE(m.release_year, 0), COALESCE(m.duration_seconds / 60, 0), m.age_rating, m.is_adult, m.genres, m.cast_members, COALESCE(m.director, ''),
		m.poster_url, m.backdrop_url, m.artwork_url, m.trailer_url, m.imdb_rating, m.imdb_vote_count, m.featured, m.published,
		COALESCE(m.content_advisories, '{}'), COALESCE(ps.video_resolution, ''), COALESCE(ps.dynamic_range, ''), m.trailer_preview_url`

const movieQuery = `
	SELECT ` + movieFields + `
	FROM movies m
	JOIN playback_sources ps ON ps.id = m.playback_source_id
	JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
	WHERE ` + movieEligibility

const movieEligibility = `m.published = TRUE AND m.archived_at IS NULL AND ps.active = TRUE AND ps.validation_status = 'VALID'
	  AND (m.publish_from IS NULL OR m.publish_from <= now())
	  AND (m.publish_until IS NULL OR m.publish_until > now())
	  AND UPPER(BTRIM(m.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND content_maturity_level(m.age_rating, m.is_adult) <= p.maturity_level
 AND (NOT m.is_adult OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18))`

func scanMovie(row rowScanner) (domain.Movie, error) {
	var movie domain.Movie
	err := row.Scan(&movie.ID, &movie.IMDbID, &movie.Title, &movie.OriginalTitle, &movie.Description,
		&movie.Year, &movie.RuntimeMinutes, &movie.AgeRating, &movie.Adult, &movie.Genres, &movie.Cast, &movie.Director,
		&movie.PosterURL, &movie.BackdropURL, &movie.ArtworkURL, &movie.TrailerURL, &movie.IMDbRating, &movie.IMDbVoteCount,
		&movie.Featured, &movie.Published, &movie.ContentAdvisories, &movie.VideoPresentation.Resolution, &movie.VideoPresentation.DynamicRange, &movie.TrailerPreviewURL)
	return movie, err
}

func scanMovieWithViewCount(row rowScanner, item *domain.RankedMovie) error {
	movie := &item.Movie
	return row.Scan(&movie.ID, &movie.IMDbID, &movie.Title, &movie.OriginalTitle, &movie.Description,
		&movie.Year, &movie.RuntimeMinutes, &movie.AgeRating, &movie.Adult, &movie.Genres, &movie.Cast, &movie.Director,
		&movie.PosterURL, &movie.BackdropURL, &movie.ArtworkURL, &movie.TrailerURL, &movie.IMDbRating, &movie.IMDbVoteCount,
		&movie.Featured, &movie.Published, &movie.ContentAdvisories, &movie.VideoPresentation.Resolution, &movie.VideoPresentation.DynamicRange, &movie.TrailerPreviewURL,
		&item.ViewCount)
}
