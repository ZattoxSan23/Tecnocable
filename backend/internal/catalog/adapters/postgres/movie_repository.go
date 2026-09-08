package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"tecnocable-go/backend/internal/catalog/domain"
)

func (repository Repository) ListMovies(ctx context.Context, customerRef, profileID string) ([]domain.Movie, error) {
	rows, err := repository.database.Query(ctx, movieQuery+` ORDER BY m.featured DESC, m.priority DESC, m.title`, profileID, customerRef)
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

func (repository Repository) GetMovie(ctx context.Context, customerRef, profileID, movieID string) (domain.Movie, error) {
	movie, err := scanMovie(repository.database.QueryRow(ctx, movieQuery+` AND m.id = $3`, profileID, customerRef, movieID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Movie{}, ErrChannelNotFound
	}
	return movie, err
}

const movieQuery = `
	SELECT m.id::text, COALESCE(m.imdb_id, ''), m.title, COALESCE(m.original_title, ''), COALESCE(m.synopsis, ''),
		COALESCE(m.release_year, 0), COALESCE(m.duration_seconds / 60, 0), m.age_rating, m.genres, m.cast_members, COALESCE(m.director, ''),
		m.poster_url, m.backdrop_url, m.artwork_url, m.trailer_url, m.imdb_rating, m.imdb_vote_count, m.featured, m.published,
		COALESCE(m.content_advisories, '{}'), COALESCE(ps.video_resolution, ''), COALESCE(ps.dynamic_range, '')
	FROM movies m
	JOIN playback_sources ps ON ps.id = m.playback_source_id
	JOIN profiles p ON p.id = $1 AND p.customer_ref = $2
	WHERE m.published = TRUE AND m.archived_at IS NULL AND ps.active = TRUE AND ps.validation_status = 'VALID'
	  AND (m.publish_from IS NULL OR m.publish_from <= now())
	  AND (m.publish_until IS NULL OR m.publish_until > now())
	  AND (p.profile_type <> 'KIDS' OR (m.is_adult = FALSE AND m.age_rating NOT IN ('18+', 'R', 'NC-17')))`

func scanMovie(row rowScanner) (domain.Movie, error) {
	var movie domain.Movie
	err := row.Scan(&movie.ID, &movie.IMDbID, &movie.Title, &movie.OriginalTitle, &movie.Description,
		&movie.Year, &movie.RuntimeMinutes, &movie.AgeRating, &movie.Genres, &movie.Cast, &movie.Director,
		&movie.PosterURL, &movie.BackdropURL, &movie.ArtworkURL, &movie.TrailerURL, &movie.IMDbRating, &movie.IMDbVoteCount,
		&movie.Featured, &movie.Published, &movie.ContentAdvisories, &movie.VideoPresentation.Resolution, &movie.VideoPresentation.DynamicRange)
	return movie, err
}
