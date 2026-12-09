-- +goose Up
CREATE TABLE marker_analysis_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    episode_id UUID REFERENCES episodes(id) ON DELETE CASCADE,
    movie_id UUID REFERENCES movies(id) ON DELETE CASCADE,
    run_id UUID NOT NULL DEFAULT gen_random_uuid(),
    status TEXT NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING','RUNNING','COMPLETED','FAILED')),
    stage TEXT NOT NULL DEFAULT 'QUEUED',
    progress_percent INTEGER NOT NULL DEFAULT 0
        CHECK (progress_percent >= 0 AND progress_percent <= 100),
    source_fingerprint TEXT NOT NULL DEFAULT '',
    analyzer_version TEXT NOT NULL DEFAULT 'credits-v5',
    current_message TEXT NOT NULL DEFAULT '',
    safe_error TEXT,
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((episode_id IS NOT NULL) <> (movie_id IS NOT NULL))
);

CREATE UNIQUE INDEX marker_analysis_jobs_episode_idx
    ON marker_analysis_jobs(episode_id) WHERE episode_id IS NOT NULL;
CREATE UNIQUE INDEX marker_analysis_jobs_movie_idx
    ON marker_analysis_jobs(movie_id) WHERE movie_id IS NOT NULL;
CREATE INDEX marker_analysis_jobs_due_idx
    ON marker_analysis_jobs(status, next_attempt_at, requested_at);

-- +goose Down
DROP TABLE IF EXISTS marker_analysis_jobs;
