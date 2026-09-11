-- +goose Up
CREATE TABLE media_analysis_artifacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    episode_id UUID REFERENCES episodes(id) ON DELETE CASCADE,
    movie_id UUID REFERENCES movies(id) ON DELETE CASCADE,
    source_fingerprint TEXT NOT NULL,
    analyzer_version TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('PENDING','RUNNING','COMPLETED','FAILED')),
    duration_millis BIGINT NOT NULL DEFAULT 0 CHECK (duration_millis >= 0),
    feature_manifest JSONB NOT NULL DEFAULT '{}'::jsonb,
    artifact_prefix TEXT NOT NULL DEFAULT '',
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((episode_id IS NOT NULL) <> (movie_id IS NOT NULL))
);

CREATE UNIQUE INDEX media_analysis_artifacts_episode_source_idx
    ON media_analysis_artifacts(episode_id, source_fingerprint, analyzer_version)
    WHERE episode_id IS NOT NULL;
CREATE UNIQUE INDEX media_analysis_artifacts_movie_source_idx
    ON media_analysis_artifacts(movie_id, source_fingerprint, analyzer_version)
    WHERE movie_id IS NOT NULL;

CREATE TABLE marker_certifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    episode_id UUID REFERENCES episodes(id) ON DELETE CASCADE,
    movie_id UUID REFERENCES movies(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('INTRO','CREDITS','POST_CREDITS')),
    status TEXT NOT NULL CHECK (status IN ('AUTO_CERTIFIED','AUTO_REVIEW','HUMAN_CERTIFIED','MANUAL','REJECTED','FAILED')),
    locked BOOLEAN NOT NULL DEFAULT FALSE,
    predicted_start_millis BIGINT NOT NULL DEFAULT 0 CHECK (predicted_start_millis >= 0),
    predicted_end_millis BIGINT NOT NULL DEFAULT 0 CHECK (predicted_end_millis >= 0),
    published_start_millis BIGINT NOT NULL DEFAULT 0 CHECK (published_start_millis >= 0),
    published_end_millis BIGINT NOT NULL DEFAULT 0 CHECK (published_end_millis >= 0),
    existence_confidence DOUBLE PRECISION CHECK (existence_confidence IS NULL OR (existence_confidence >= 0 AND existence_confidence <= 1)),
    boundary_confidence DOUBLE PRECISION CHECK (boundary_confidence IS NULL OR (boundary_confidence >= 0 AND boundary_confidence <= 1)),
    source_fingerprint TEXT NOT NULL DEFAULT '',
    analyzer_version TEXT NOT NULL DEFAULT '',
    decision_reason TEXT NOT NULL DEFAULT '',
    evidence JSONB NOT NULL DEFAULT '{}'::jsonb,
    human_reviewed_by UUID REFERENCES admin_users(id) ON DELETE SET NULL,
    locked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((episode_id IS NOT NULL) <> (movie_id IS NOT NULL)),
    CHECK (predicted_end_millis = 0 OR predicted_end_millis > predicted_start_millis),
    CHECK (published_end_millis = 0 OR published_end_millis > published_start_millis),
    CHECK (NOT locked OR status IN ('HUMAN_CERTIFIED','MANUAL'))
);

CREATE UNIQUE INDEX marker_certifications_episode_kind_idx
    ON marker_certifications(episode_id, kind) WHERE episode_id IS NOT NULL;
CREATE UNIQUE INDEX marker_certifications_movie_kind_idx
    ON marker_certifications(movie_id, kind) WHERE movie_id IS NOT NULL;
CREATE INDEX marker_certifications_status_created_idx
    ON marker_certifications(status, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS marker_certifications;
DROP TABLE IF EXISTS media_analysis_artifacts;
