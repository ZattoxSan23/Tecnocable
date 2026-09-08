-- +goose Up
ALTER TABLE channels ADD COLUMN IF NOT EXISTS last_thumbnail_attempt_at TIMESTAMPTZ;
ALTER TABLE channels ADD COLUMN IF NOT EXISTS last_thumbnail_success_at TIMESTAMPTZ;
ALTER TABLE channels ADD COLUMN IF NOT EXISTS thumbnail_capture_failures INTEGER NOT NULL DEFAULT 0 CHECK (thumbnail_capture_failures >= 0);
ALTER TABLE channels ADD COLUMN IF NOT EXISTS thumbnail_next_retry_at TIMESTAMPTZ;
ALTER TABLE channels ADD COLUMN IF NOT EXISTS thumbnail_interval_minutes INTEGER NOT NULL DEFAULT 30 CHECK (thumbnail_interval_minutes BETWEEN 5 AND 1440);

CREATE INDEX IF NOT EXISTS channels_thumbnail_due_idx
    ON channels(thumbnail_next_retry_at, last_thumbnail_success_at)
    WHERE active=TRUE AND published=TRUE AND archived_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS channels_thumbnail_due_idx;
ALTER TABLE channels DROP COLUMN IF EXISTS thumbnail_interval_minutes;
ALTER TABLE channels DROP COLUMN IF EXISTS thumbnail_next_retry_at;
ALTER TABLE channels DROP COLUMN IF EXISTS thumbnail_capture_failures;
ALTER TABLE channels DROP COLUMN IF EXISTS last_thumbnail_success_at;
ALTER TABLE channels DROP COLUMN IF EXISTS last_thumbnail_attempt_at;
