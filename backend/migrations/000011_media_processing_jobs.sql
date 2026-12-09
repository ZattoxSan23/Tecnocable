-- +goose Up
CREATE TABLE media_processing_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type TEXT NOT NULL CHECK (entity_type IN ('MOVIE', 'EPISODE')),
    entity_id UUID NOT NULL,
    job_type TEXT NOT NULL CHECK (job_type IN ('ARTWORK_CAPTURE', 'SCRUB_PREVIEW')),
    status TEXT NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'RUNNING', 'COMPLETED', 'FAILED')),
    progress_percent INTEGER NOT NULL DEFAULT 0 CHECK (progress_percent BETWEEN 0 AND 100),
    stage TEXT NOT NULL DEFAULT 'QUEUED',
    safe_error TEXT,
    attempts INTEGER NOT NULL DEFAULT 0,
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(entity_type, entity_id, job_type)
);

CREATE INDEX media_processing_jobs_due_idx
    ON media_processing_jobs(next_attempt_at, requested_at)
    WHERE status IN ('PENDING', 'FAILED', 'RUNNING');

-- +goose Down
DROP TABLE IF EXISTS media_processing_jobs;
