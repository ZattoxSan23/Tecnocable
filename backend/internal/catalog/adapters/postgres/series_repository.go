package postgres

import (
	"context"
	"fmt"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
)

func (repository Repository) ListSeries(ctx context.Context, query application.Query) ([]domain.Series, error) {
	sql := `SELECT s.id::text,s.title,s.synopsis,COALESCE(s.release_year,0),s.age_rating,s.is_adult,s.genres,s.cast_members,s.poster_url,s.backdrop_url,s.trailer_url,s.trailer_preview_url,s.featured,first_episode.id::text,COALESCE(s.content_advisories,'{}'),COALESCE(first_episode.video_resolution,''),COALESCE(first_episode.dynamic_range,'') FROM series s JOIN profiles p ON p.id=$1 AND p.customer_ref=$2 LEFT JOIN LATERAL(SELECT e.id,ps.video_resolution,ps.dynamic_range FROM seasons sn JOIN episodes e ON e.season_id=sn.id JOIN playback_sources ps ON ps.id=e.playback_source_id WHERE sn.series_id=s.id AND sn.archived_at IS NULL AND e.published=TRUE AND e.archived_at IS NULL AND ps.active=TRUE AND ps.validation_status='VALID' AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level AND (NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)) ORDER BY sn.season_number,e.episode_number LIMIT 1)first_episode ON TRUE WHERE s.published=TRUE AND s.archived_at IS NULL AND first_episode.id IS NOT NULL AND (s.publish_from IS NULL OR s.publish_from<=now()) AND (s.publish_until IS NULL OR s.publish_until>now()) AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND content_maturity_level(s.age_rating, s.is_adult) <= p.maturity_level AND (NOT s.is_adult OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18))`
	args := []any{query.ProfileID, query.CustomerRef, query.AdultAccess.Allowed}
	if query.Limit > 0 {
		sql += ` AND ($4 = '' OR strpos(lower(s.title), lower($4)) > 0)
			AND ($5 = '' OR EXISTS (SELECT 1 FROM unnest(s.genres) genre WHERE lower(btrim(genre)) = lower($5)))
			ORDER BY CASE WHEN lower(s.title) = lower($4) THEN 0 WHEN strpos(lower(s.title), lower($4)) = 1 THEN 1 ELSE 2 END,
			s.featured DESC,s.priority DESC,s.title,s.id LIMIT $6 OFFSET $7`
		args = append(args, query.Search, query.Genre, query.Limit+1, query.Offset)
	} else {
		sql += ` ORDER BY s.featured DESC,s.priority DESC,s.title,s.id`
	}
	rows, err := repository.database.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list series: %w", err)
	}
	defer rows.Close()
	items := []domain.Series{}
	for rows.Next() {
		var item domain.Series
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.Year, &item.AgeRating, &item.Adult, &item.Genres, &item.Cast, &item.PosterURL, &item.BackdropURL, &item.TrailerURL, &item.TrailerPreviewURL, &item.Featured, &item.FirstEpisodeID, &item.ContentAdvisories, &item.VideoPresentation.Resolution, &item.VideoPresentation.DynamicRange); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (repository Repository) GetSeriesDetail(ctx context.Context, query application.Query, id string) (domain.SeriesDetail, error) {
	var item domain.Series
	err := repository.database.QueryRow(ctx, `SELECT s.id::text,s.title,s.synopsis,COALESCE(s.release_year,0),s.age_rating,s.is_adult,s.genres,s.cast_members,s.poster_url,s.backdrop_url,s.trailer_url,s.trailer_preview_url,s.featured,COALESCE(first_episode.id::text,''),COALESCE(s.content_advisories,'{}'),COALESCE(first_episode.video_resolution,''),COALESCE(first_episode.dynamic_range,'') FROM series s JOIN profiles p ON p.id=$1 AND p.customer_ref=$2 LEFT JOIN LATERAL(SELECT e.id,ps.video_resolution,ps.dynamic_range FROM seasons sn JOIN episodes e ON e.season_id=sn.id JOIN playback_sources ps ON ps.id=e.playback_source_id WHERE sn.series_id=s.id AND sn.archived_at IS NULL AND e.published=TRUE AND e.archived_at IS NULL AND ps.active=TRUE AND ps.validation_status='VALID' AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level AND (NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)) ORDER BY sn.season_number,e.episode_number LIMIT 1)first_episode ON TRUE WHERE s.id=$4 AND s.published=TRUE AND s.archived_at IS NULL AND (s.publish_from IS NULL OR s.publish_from<=now()) AND (s.publish_until IS NULL OR s.publish_until>now()) AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND content_maturity_level(s.age_rating, s.is_adult) <= p.maturity_level AND (NOT s.is_adult OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18))`, query.ProfileID, query.CustomerRef, query.AdultAccess.Allowed, id).Scan(&item.ID, &item.Title, &item.Description, &item.Year, &item.AgeRating, &item.Adult, &item.Genres, &item.Cast, &item.PosterURL, &item.BackdropURL, &item.TrailerURL, &item.TrailerPreviewURL, &item.Featured, &item.FirstEpisodeID, &item.ContentAdvisories, &item.VideoPresentation.Resolution, &item.VideoPresentation.DynamicRange)
	if err != nil {
		return domain.SeriesDetail{}, fmt.Errorf("get series: %w", err)
	}
	seasonRows, err := repository.database.Query(ctx, `SELECT id::text,series_id::text,season_number,COALESCE(title,'') FROM seasons WHERE series_id=$1 AND archived_at IS NULL ORDER BY season_number,display_order`, id)
	if err != nil {
		return domain.SeriesDetail{}, fmt.Errorf("list seasons: %w", err)
	}
	defer seasonRows.Close()
	seasons := make([]domain.Season, 0)
	indexByID := map[string]int{}
	for seasonRows.Next() {
		var season domain.Season
		if err := seasonRows.Scan(&season.ID, &season.SeriesID, &season.Number, &season.Title); err != nil {
			return domain.SeriesDetail{}, err
		}
		indexByID[season.ID] = len(seasons)
		seasons = append(seasons, season)
	}
	if err := seasonRows.Err(); err != nil {
		return domain.SeriesDetail{}, err
	}
	episodeRows, err := repository.database.Query(ctx, `SELECT e.id::text,sn.id::text,s.id::text,s.title,sn.season_number,e.episode_number,e.title,(s.is_adult OR e.is_adult),s.age_rating,e.synopsis,COALESCE(e.duration_seconds/60,0),e.thumbnail_url,e.artwork_url,COALESCE(e.intro_start_seconds,0),COALESCE(e.intro_end_seconds,0),COALESCE(e.intro_detection_method,'NONE'),COALESCE(e.intro_detection_status,'NOT_ANALYZED'),COALESCE(e.credits_start_seconds,0),COALESCE(e.credits_detection_method,'NONE'),COALESCE(e.credits_detection_status,'NOT_ANALYZED'),(ps.id IS NOT NULL AND ps.active=TRUE AND ps.validation_status='VALID'),COALESCE(NULLIF(e.content_advisories,'{}'),s.content_advisories,'{}'),COALESCE(ps.video_resolution,''),COALESCE(ps.dynamic_range,'') FROM episodes e JOIN seasons sn ON sn.id=e.season_id JOIN series s ON s.id=sn.series_id JOIN profiles p ON p.id=$1 AND p.customer_ref=$2 LEFT JOIN playback_sources ps ON ps.id=e.playback_source_id WHERE s.id=$4 AND e.published=TRUE AND e.archived_at IS NULL AND sn.archived_at IS NULL AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level AND (NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)) ORDER BY sn.season_number,e.display_order,e.episode_number`, query.ProfileID, query.CustomerRef, query.AdultAccess.Allowed, id)
	if err != nil {
		return domain.SeriesDetail{}, fmt.Errorf("list episodes: %w", err)
	}
	defer episodeRows.Close()
	for episodeRows.Next() {
		var episode domain.Episode
		if err := episodeRows.Scan(&episode.ID, &episode.SeasonID, &episode.SeriesID, &episode.SeriesTitle, &episode.SeasonNumber, &episode.EpisodeNumber, &episode.Title, &episode.Adult, &episode.AgeRating, &episode.Description, &episode.RuntimeMinutes, &episode.ThumbnailURL, &episode.ArtworkURL, &episode.IntroStartSeconds, &episode.IntroEndSeconds, &episode.IntroDetectionMethod, &episode.IntroDetectionStatus, &episode.CreditsStartSeconds, &episode.CreditsDetectionMethod, &episode.CreditsDetectionStatus, &episode.Playable, &episode.ContentAdvisories, &episode.VideoPresentation.Resolution, &episode.VideoPresentation.DynamicRange); err != nil {
			return domain.SeriesDetail{}, err
		}
		index, ok := indexByID[episode.SeasonID]
		if !ok {
			continue
		}
		seasons[index].Episodes = append(seasons[index].Episodes, episode)
	}
	if err := episodeRows.Err(); err != nil {
		return domain.SeriesDetail{}, err
	}
	filtered := seasons[:0]
	for _, season := range seasons {
		if len(season.Episodes) == 0 {
			continue
		}
		filtered = append(filtered, season)
	}
	return domain.SeriesDetail{Series: item, Seasons: filtered}, nil
}

func (repository Repository) GetEpisode(ctx context.Context, query application.Query, id string) (domain.Episode, error) {
	var item domain.Episode
	err := repository.database.QueryRow(ctx, `
		SELECT e.id::text,sn.id::text,s.id::text,s.title,sn.season_number,e.episode_number,e.title,(s.is_adult OR e.is_adult),s.age_rating,e.synopsis,
			COALESCE(e.duration_seconds/60,0),e.thumbnail_url,e.artwork_url,
			CASE WHEN intro_marker.status IS NULL THEN COALESCE(e.intro_start_seconds,0)
				 WHEN intro_marker.status IN ('AUTO_CERTIFIED','HUMAN_CERTIFIED','MANUAL') THEN (intro_marker.published_start_millis+999)/1000 ELSE 0 END,
			CASE WHEN intro_marker.status IS NULL THEN COALESCE(e.intro_end_seconds,0)
				 WHEN intro_marker.status IN ('AUTO_CERTIFIED','HUMAN_CERTIFIED','MANUAL') THEN (intro_marker.published_end_millis+999)/1000 ELSE 0 END,
			CASE WHEN intro_marker.status IS NULL THEN COALESCE(e.intro_detection_method,'NONE')
				 WHEN intro_marker.status='AUTO_CERTIFIED' THEN 'AUTOMATIC'
				 WHEN intro_marker.status IN ('HUMAN_CERTIFIED','MANUAL') THEN 'MANUAL' ELSE 'NONE' END,
			CASE WHEN intro_marker.status IS NULL THEN COALESCE(e.intro_detection_status,'NOT_ANALYZED')
				 WHEN intro_marker.status='AUTO_CERTIFIED' THEN 'DETECTED'
				 WHEN intro_marker.status IN ('HUMAN_CERTIFIED','MANUAL') THEN 'CONFIRMED' ELSE 'NOT_ANALYZED' END,
			CASE WHEN credits_marker.status IS NULL THEN COALESCE(e.credits_start_seconds,0)
				 WHEN credits_marker.status IN ('AUTO_CERTIFIED','HUMAN_CERTIFIED','MANUAL') THEN (credits_marker.published_start_millis+999)/1000 ELSE 0 END,
			CASE WHEN credits_marker.status IS NULL THEN COALESCE(e.credits_detection_method,'NONE')
				 WHEN credits_marker.status='AUTO_CERTIFIED' THEN 'AUTOMATIC'
				 WHEN credits_marker.status IN ('HUMAN_CERTIFIED','MANUAL') THEN 'MANUAL' ELSE 'NONE' END,
			CASE WHEN credits_marker.status IS NULL THEN COALESCE(e.credits_detection_status,'NOT_ANALYZED')
				 WHEN credits_marker.status='AUTO_CERTIFIED' THEN 'DETECTED'
				 WHEN credits_marker.status IN ('HUMAN_CERTIFIED','MANUAL') THEN 'CONFIRMED' ELSE 'NOT_ANALYZED' END,
			(ps.id IS NOT NULL AND ps.active=TRUE AND ps.validation_status='VALID'),COALESCE(NULLIF(e.content_advisories,'{}'),s.content_advisories,'{}'),COALESCE(ps.video_resolution,''),COALESCE(ps.dynamic_range,'')
		FROM episodes e JOIN seasons sn ON sn.id=e.season_id JOIN series s ON s.id=sn.series_id
		JOIN profiles p ON p.id=$1 AND p.customer_ref=$2 JOIN playback_sources ps ON ps.id=e.playback_source_id
		LEFT JOIN marker_certifications intro_marker ON intro_marker.episode_id=e.id AND intro_marker.kind='INTRO'
		LEFT JOIN marker_certifications credits_marker ON credits_marker.episode_id=e.id AND credits_marker.kind='CREDITS'
		WHERE e.id=$4 AND e.published=TRUE AND s.published=TRUE AND ps.active=TRUE AND ps.validation_status='VALID'
			AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level AND (NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18))`, query.ProfileID, query.CustomerRef, query.AdultAccess.Allowed, id).Scan(&item.ID, &item.SeasonID, &item.SeriesID, &item.SeriesTitle, &item.SeasonNumber, &item.EpisodeNumber, &item.Title, &item.Adult, &item.AgeRating, &item.Description, &item.RuntimeMinutes, &item.ThumbnailURL, &item.ArtworkURL, &item.IntroStartSeconds, &item.IntroEndSeconds, &item.IntroDetectionMethod, &item.IntroDetectionStatus, &item.CreditsStartSeconds, &item.CreditsDetectionMethod, &item.CreditsDetectionStatus, &item.Playable, &item.ContentAdvisories, &item.VideoPresentation.Resolution, &item.VideoPresentation.DynamicRange)
	if err != nil {
		return domain.Episode{}, fmt.Errorf("get episode: %w", err)
	}
	return item, nil
}
func (repository Repository) GetNextEpisode(ctx context.Context, query application.Query, id string) (domain.Episode, error) {
	// An inaccessible episode must not disclose its place in a series through
	// a subsequent ordinary episode.
	if _, err := repository.GetEpisode(ctx, query, id); err != nil {
		return domain.Episode{}, err
	}
	var nextID string
	err := repository.database.QueryRow(ctx, `WITH current AS(SELECT sn.series_id,sn.season_number,e.episode_number FROM episodes e JOIN seasons sn ON sn.id=e.season_id WHERE e.id=$4) SELECT e.id::text FROM current c JOIN seasons sn ON sn.series_id=c.series_id AND sn.archived_at IS NULL JOIN series s ON s.id=sn.series_id JOIN episodes e ON e.season_id=sn.id JOIN playback_sources ps ON ps.id=e.playback_source_id JOIN profiles p ON p.id=$1 AND p.customer_ref=$2 WHERE e.published=TRUE AND e.archived_at IS NULL AND ps.active=TRUE AND ps.validation_status='VALID' AND UPPER(BTRIM(s.age_rating)) IN ('ATP', 'APT', 'G', 'TP', '7+', '+7', '13+', '+13', 'PG-13', '16+', '+16', '18+', '+18', 'R', 'NC-17') AND content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level AND (NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)) AND (sn.season_number,e.episode_number)>(c.season_number,c.episode_number) ORDER BY sn.season_number,e.display_order,e.episode_number LIMIT 1`, query.ProfileID, query.CustomerRef, query.AdultAccess.Allowed, id).Scan(&nextID)
	if err != nil {
		return domain.Episode{}, err
	}
	return repository.GetEpisode(ctx, query, nextID)
}
