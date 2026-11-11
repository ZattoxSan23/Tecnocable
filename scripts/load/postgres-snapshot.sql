-- Read-only counters for snapshots immediately before and after a load run.
-- Use the same database and PostgreSQL instance for both captures.
SELECT now() AS captured_at, current_database() AS database, current_setting('server_version') AS version;

SELECT numbackends, xact_commit, xact_rollback, blks_read, blks_hit,
       tup_inserted, tup_updated, tup_deleted, deadlocks, temp_bytes,
       blk_read_time, blk_write_time
FROM pg_stat_database
WHERE datname = current_database();

SELECT wal_records, wal_fpi, wal_bytes
FROM pg_stat_wal;

SELECT COALESCE(wait_event_type, 'running') AS wait_type,
       COALESCE(wait_event, 'none') AS wait_event, count(*) AS sessions
FROM pg_stat_activity
WHERE datname = current_database() AND pid <> pg_backend_pid()
GROUP BY 1, 2
ORDER BY sessions DESC;

SELECT count(*) AS waiting_locks
FROM pg_locks
WHERE NOT granted AND pid IN (
    SELECT pid FROM pg_stat_activity WHERE datname = current_database()
);

SELECT schemaname, relname, n_live_tup, n_dead_tup, seq_scan, idx_scan,
       n_tup_ins, n_tup_upd, n_tup_del
FROM pg_stat_user_tables
WHERE relname IN (
    'playback_progress', 'audience_profile_clock', 'audience_sessions',
    'audience_presence_samples', 'ad_delivery_opportunities'
)
ORDER BY schemaname, relname;
