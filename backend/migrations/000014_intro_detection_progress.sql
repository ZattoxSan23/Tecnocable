-- +goose Up
ALTER TABLE intro_detection_jobs
    ADD COLUMN IF NOT EXISTS stage TEXT NOT NULL DEFAULT 'QUEUED',
    ADD COLUMN IF NOT EXISTS progress_percent INTEGER NOT NULL DEFAULT 0 CHECK (progress_percent BETWEEN 0 AND 100),
    ADD COLUMN IF NOT EXISTS episodes_total INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS episodes_completed INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS eligible_episode_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS result_code TEXT,
    ADD COLUMN IF NOT EXISTS result_message TEXT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE intro_detection_jobs
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS result_message,
    DROP COLUMN IF EXISTS result_code,
    DROP COLUMN IF EXISTS eligible_episode_count,
    DROP COLUMN IF EXISTS episodes_completed,
    DROP COLUMN IF EXISTS episodes_total,
    DROP COLUMN IF EXISTS progress_percent,
    DROP COLUMN IF EXISTS stage;
