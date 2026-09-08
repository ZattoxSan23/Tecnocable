-- +goose Up
ALTER TABLE playback_progress
    ADD COLUMN IF NOT EXISTS completed BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS playback_progress_continue_watching_idx
    ON playback_progress(profile_id, updated_at DESC)
    WHERE completed = FALSE;

-- +goose Down
DROP INDEX IF EXISTS playback_progress_continue_watching_idx;
ALTER TABLE playback_progress DROP COLUMN IF EXISTS completed;
