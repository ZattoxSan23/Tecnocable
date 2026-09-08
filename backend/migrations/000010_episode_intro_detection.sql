-- +goose Up
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS intro_detection_method TEXT NOT NULL DEFAULT 'NONE'
    CHECK (intro_detection_method IN ('NONE', 'AUTOMATIC', 'MANUAL'));
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS intro_detection_status TEXT NOT NULL DEFAULT 'NOT_ANALYZED'
    CHECK (intro_detection_status IN ('NOT_ANALYZED', 'PENDING', 'DETECTED', 'REVIEW', 'NOT_FOUND', 'FAILED', 'CONFIRMED'));
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS intro_detection_confidence DOUBLE PRECISION
    CHECK (intro_detection_confidence IS NULL OR (intro_detection_confidence >= 0 AND intro_detection_confidence <= 1));
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS intro_suggested_start_seconds BIGINT;
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS intro_suggested_end_seconds BIGINT;
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS intro_detected_at TIMESTAMPTZ;

UPDATE episodes
SET intro_detection_method='MANUAL', intro_detection_status='CONFIRMED'
WHERE COALESCE(intro_end_seconds, 0) > COALESCE(intro_start_seconds, 0);

CREATE TABLE intro_detection_jobs (
    season_id UUID PRIMARY KEY REFERENCES seasons(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'RUNNING', 'COMPLETED', 'FAILED')),
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    last_error TEXT
);
CREATE INDEX intro_detection_jobs_due_idx ON intro_detection_jobs(next_attempt_at, requested_at)
    WHERE status IN ('PENDING', 'FAILED');

-- +goose Down
DROP TABLE IF EXISTS intro_detection_jobs;
ALTER TABLE episodes DROP COLUMN IF EXISTS intro_detected_at;
ALTER TABLE episodes DROP COLUMN IF EXISTS intro_suggested_end_seconds;
ALTER TABLE episodes DROP COLUMN IF EXISTS intro_suggested_start_seconds;
ALTER TABLE episodes DROP COLUMN IF EXISTS intro_detection_confidence;
ALTER TABLE episodes DROP COLUMN IF EXISTS intro_detection_status;
ALTER TABLE episodes DROP COLUMN IF EXISTS intro_detection_method;
