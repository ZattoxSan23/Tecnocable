package postgres

import (
	"context"
	"time"
)

// Snapshot persists one observed concurrency sample per UTC minute. Missing rows mean no sample.
func (r Repository) Snapshot(ctx context.Context, at time.Time) error {
	at = at.UTC()
	// All API replicas run the scheduler. A transaction-scoped advisory lock
	// lets only one replica archive and prune audience data at a time.
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var acquired bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(74162201)`).Scan(&acquired); err != nil {
		return err
	}
	if !acquired {
		return nil
	}
	_, err = tx.Exec(ctx, `WITH active AS (
 SELECT profile_id,customer_ref,content_type,state,updated_at,started_at,session_id FROM audience_sessions
 WHERE foreground AND NOT closed AND (content_id IS NULL OR lease_expires_at >= $1) AND updated_at BETWEEN $1::timestamptz - interval '90 seconds' AND $1
 ), primary_session AS (
 SELECT DISTINCT ON(profile_id) profile_id,customer_ref,content_type,state FROM active
 ORDER BY profile_id,CASE state WHEN 'PLAYING' THEN 0 WHEN 'BROWSING' THEN 1 ELSE 2 END,started_at DESC,session_id DESC
 )
 INSERT INTO audience_presence_samples(minute,sampled_at,playing_profiles,playing_accounts,playing_sessions,browsing_profiles,paused_sessions,buffering_sessions,channel_profiles,movie_profiles,episode_profiles)
 SELECT date_trunc('minute',$1::timestamptz),$1,
 COUNT(*) FILTER(WHERE state='PLAYING'),COUNT(DISTINCT customer_ref) FILTER(WHERE state='PLAYING'),
 (SELECT COUNT(*) FROM active WHERE state='PLAYING'),COUNT(*) FILTER(WHERE state='BROWSING'),
 (SELECT COUNT(*) FROM active WHERE state='PAUSED'),(SELECT COUNT(*) FROM active WHERE state='BUFFERING'),
 COUNT(*) FILTER(WHERE state='PLAYING' AND content_type='CHANNEL'),COUNT(*) FILTER(WHERE state='PLAYING' AND content_type='MOVIE'),COUNT(*) FILTER(WHERE state='PLAYING' AND content_type='EPISODE')
 FROM primary_session ON CONFLICT(minute) DO NOTHING`, at)
	if err != nil {
		return err
	}
	profileCutoff := at.Add(-90 * 24 * time.Hour)
	// DELETE RETURNING and archive UPSERT form one atomic statement. Concurrent workers
	// cannot archive a profile row twice; bounded batches avoid long cleanup locks.
	_, err = tx.Exec(ctx, `WITH moved AS (
 DELETE FROM audience_section_hourly WHERE ctid IN (SELECT ctid FROM audience_section_hourly WHERE hour < $1 ORDER BY hour LIMIT 10000)
 RETURNING hour,section,navigation_seconds,visits
 ), grouped AS (SELECT hour,section,SUM(navigation_seconds) AS seconds,SUM(visits) AS visits FROM moved GROUP BY hour,section)
 INSERT INTO audience_section_archive(hour,section,navigation_seconds,visits)
 SELECT hour,section,seconds,visits FROM grouped
 ON CONFLICT(hour,section) DO UPDATE SET navigation_seconds=audience_section_archive.navigation_seconds+EXCLUDED.navigation_seconds,visits=audience_section_archive.visits+EXCLUDED.visits`, profileCutoff)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `WITH moved AS (
 DELETE FROM audience_content_hourly WHERE ctid IN (SELECT ctid FROM audience_content_hourly WHERE hour < $1 ORDER BY hour LIMIT 10000)
 RETURNING hour,content_type,content_id,watched_seconds,starts
 ), grouped AS (SELECT hour,content_type,content_id,SUM(watched_seconds) AS seconds,SUM(starts) AS starts FROM moved GROUP BY hour,content_type,content_id)
 INSERT INTO audience_content_archive(hour,content_type,content_id,watched_seconds,starts)
 SELECT hour,content_type,content_id,seconds,starts FROM grouped
 ON CONFLICT(hour,content_type,content_id) DO UPDATE SET watched_seconds=audience_content_archive.watched_seconds+EXCLUDED.watched_seconds,starts=audience_content_archive.starts+EXCLUDED.starts`, profileCutoff)
	if err != nil {
		return err
	}
	for _, item := range []struct {
		query  string
		cutoff time.Time
	}{
		{`DELETE FROM audience_sessions WHERE ctid IN (SELECT ctid FROM audience_sessions WHERE updated_at < $1 ORDER BY updated_at LIMIT 10000)`, at.Add(-7 * 24 * time.Hour)},
		{`DELETE FROM audience_hourly_profiles WHERE ctid IN (SELECT ctid FROM audience_hourly_profiles WHERE hour < $1 ORDER BY hour LIMIT 10000)`, profileCutoff},
		{`DELETE FROM audience_hourly WHERE hour < $1`, at.AddDate(-2, 0, 0)},
		{`DELETE FROM audience_section_archive WHERE hour < $1`, at.AddDate(-2, 0, 0)},
		{`DELETE FROM audience_content_archive WHERE hour < $1`, at.AddDate(-2, 0, 0)},
		{`DELETE FROM audience_presence_samples WHERE minute < $1`, at.AddDate(-2, 0, 0)},
	} {
		if _, err = tx.Exec(ctx, item.query, item.cutoff); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
