-- +goose Up
ALTER TABLE episode_detection_evidence
    DROP CONSTRAINT IF EXISTS episode_detection_evidence_kind_check;

ALTER TABLE episode_detection_evidence
    ADD CONSTRAINT episode_detection_evidence_kind_check
        CHECK (kind IN ('INTRO', 'CREDITS', 'POST_CREDITS'));

ALTER TABLE episode_detection_evidence
    ADD COLUMN IF NOT EXISTS scope TEXT NOT NULL DEFAULT 'SEASON_CONSENSUS'
        CHECK (scope IN ('INDIVIDUAL', 'SEASON_CONSENSUS', 'FINAL_DECISION')),
    ADD COLUMN IF NOT EXISTS raw_start_seconds BIGINT,
    ADD COLUMN IF NOT EXISTS raw_end_seconds BIGINT,
    ADD COLUMN IF NOT EXISTS support_count INTEGER NOT NULL DEFAULT 1
        CHECK (support_count > 0),
    ADD COLUMN IF NOT EXISTS compared_count INTEGER NOT NULL DEFAULT 1
        CHECK (compared_count > 0),
    ADD COLUMN IF NOT EXISTS scene_score DOUBLE PRECISION
        CHECK (scene_score IS NULL OR (scene_score >= 0 AND scene_score <= 1)),
    ADD COLUMN IF NOT EXISTS text_score DOUBLE PRECISION
        CHECK (text_score IS NULL OR (text_score >= 0 AND text_score <= 1));

CREATE INDEX IF NOT EXISTS episode_detection_evidence_scope_created_idx
    ON episode_detection_evidence(scope, created_at DESC);

ALTER TABLE intro_detection_jobs
    ADD COLUMN IF NOT EXISTS run_id UUID NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN IF NOT EXISTS current_episode_id UUID REFERENCES episodes(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS windows_total INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS windows_completed INTEGER NOT NULL DEFAULT 0;

-- +goose Down
DROP INDEX IF EXISTS episode_detection_evidence_scope_created_idx;
ALTER TABLE intro_detection_jobs
    DROP COLUMN IF EXISTS windows_completed,
    DROP COLUMN IF EXISTS windows_total,
    DROP COLUMN IF EXISTS current_episode_id,
    DROP COLUMN IF EXISTS run_id;
ALTER TABLE episode_detection_evidence
    DROP COLUMN IF EXISTS text_score,
    DROP COLUMN IF EXISTS scene_score,
    DROP COLUMN IF EXISTS compared_count,
    DROP COLUMN IF EXISTS support_count,
    DROP COLUMN IF EXISTS raw_end_seconds,
    DROP COLUMN IF EXISTS raw_start_seconds,
    DROP COLUMN IF EXISTS scope;
ALTER TABLE episode_detection_evidence
    DROP CONSTRAINT IF EXISTS episode_detection_evidence_kind_check;
ALTER TABLE episode_detection_evidence
    ADD CONSTRAINT episode_detection_evidence_kind_check
        CHECK (kind IN ('INTRO', 'CREDITS'));
