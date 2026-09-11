-- +goose Up
ALTER TABLE episodes
    ADD COLUMN IF NOT EXISTS credits_detection_method TEXT NOT NULL DEFAULT 'NONE'
        CHECK (credits_detection_method IN ('NONE', 'AUTOMATIC', 'MANUAL')),
    ADD COLUMN IF NOT EXISTS credits_detection_status TEXT NOT NULL DEFAULT 'NOT_ANALYZED'
        CHECK (credits_detection_status IN ('NOT_ANALYZED', 'PENDING', 'DETECTED', 'REVIEW', 'NOT_FOUND', 'FAILED', 'CONFIRMED')),
    ADD COLUMN IF NOT EXISTS credits_detection_confidence DOUBLE PRECISION
        CHECK (credits_detection_confidence IS NULL OR (credits_detection_confidence >= 0 AND credits_detection_confidence <= 1)),
    ADD COLUMN IF NOT EXISTS credits_suggested_start_seconds BIGINT,
    ADD COLUMN IF NOT EXISTS credits_detected_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS intro_algorithm_version TEXT,
    ADD COLUMN IF NOT EXISTS credits_algorithm_version TEXT;

CREATE TABLE episode_detection_evidence (
    episode_id UUID NOT NULL REFERENCES episodes(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('INTRO', 'CREDITS')),
    algorithm_version TEXT NOT NULL,
    start_seconds BIGINT NOT NULL,
    end_seconds BIGINT NOT NULL,
    audio_score DOUBLE PRECISION NOT NULL CHECK (audio_score >= 0 AND audio_score <= 1),
    visual_score DOUBLE PRECISION CHECK (visual_score >= 0 AND visual_score <= 1),
    coverage_score DOUBLE PRECISION NOT NULL CHECK (coverage_score >= 0 AND coverage_score <= 1),
    position_score DOUBLE PRECISION NOT NULL CHECK (position_score >= 0 AND position_score <= 1),
    confidence DOUBLE PRECISION NOT NULL CHECK (confidence >= 0 AND confidence <= 1),
    class TEXT NOT NULL,
    explanation JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (episode_id, kind, algorithm_version)
);

CREATE INDEX episode_detection_evidence_kind_created_idx
    ON episode_detection_evidence(kind, created_at DESC);

UPDATE episodes
SET intro_detection_method = 'NONE',
    intro_detection_status = 'NOT_ANALYZED',
    intro_detection_confidence = NULL,
    intro_suggested_start_seconds = NULL,
    intro_suggested_end_seconds = NULL
WHERE intro_detection_method = 'MANUAL'
  AND COALESCE(intro_start_seconds, 0) = COALESCE(intro_end_seconds, 0);

UPDATE episodes
SET credits_detection_status = 'REVIEW',
    credits_suggested_start_seconds = credits_start_seconds,
    credits_algorithm_version = 'legacy-unverified'
WHERE COALESCE(credits_start_seconds, 0) > 0
  AND credits_detection_method = 'NONE';

-- +goose Down
DROP TABLE IF EXISTS episode_detection_evidence;
ALTER TABLE episodes
    DROP COLUMN IF EXISTS credits_algorithm_version,
    DROP COLUMN IF EXISTS intro_algorithm_version,
    DROP COLUMN IF EXISTS credits_detected_at,
    DROP COLUMN IF EXISTS credits_suggested_start_seconds,
    DROP COLUMN IF EXISTS credits_detection_confidence,
    DROP COLUMN IF EXISTS credits_detection_status,
    DROP COLUMN IF EXISTS credits_detection_method;
