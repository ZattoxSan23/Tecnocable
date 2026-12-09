-- +goose Up
ALTER TABLE playback_sources DROP CONSTRAINT IF EXISTS playback_sources_source_type_check;
ALTER TABLE playback_sources ADD CONSTRAINT playback_sources_source_type_check CHECK(source_type IN ('MP4','HLS','MKV','WEBM','AVI','DASH'));
ALTER TABLE playback_sources
 ADD COLUMN source_revision BIGINT NOT NULL DEFAULT 1,
 ADD COLUMN pending_source_url_encrypted BYTEA,
 ADD COLUMN pending_source_type TEXT,
 ADD COLUMN input_format TEXT,
 ADD COLUMN playback_format TEXT,
 ADD COLUMN preparation_status TEXT NOT NULL DEFAULT 'PENDING' CHECK(preparation_status IN ('PENDING','QUEUED','RUNNING','READY','FAILED')),
 ADD COLUMN preparation_error TEXT,
 ADD COLUMN prepared_object_key TEXT;
UPDATE playback_sources SET input_format=source_type,playback_format=source_type,preparation_status='READY' WHERE validation_status='VALID';
ALTER TABLE media_processing_jobs DROP CONSTRAINT IF EXISTS media_processing_jobs_job_type_check;
ALTER TABLE media_processing_jobs ADD CONSTRAINT media_processing_jobs_job_type_check CHECK(job_type IN ('ARTWORK_CAPTURE','SCRUB_PREVIEW','VOD_PREPARE'));
ALTER TABLE media_processing_jobs ADD COLUMN vod_source_id UUID REFERENCES playback_sources(id) ON DELETE CASCADE, ADD COLUMN vod_revision BIGINT, ADD COLUMN vod_claim_token UUID, ADD COLUMN vod_lease_expires_at TIMESTAMPTZ;
-- +goose Down
-- Application rollback and schema rollback are separate operations. Keep this
-- schema until prepared/private references and candidate work are migrated by
-- an explicit maintenance procedure; dropping them would expose wrong originals.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM playback_sources
        WHERE prepared_object_key IS NOT NULL
           OR pending_source_url_encrypted IS NOT NULL
           OR pending_source_type IS NOT NULL
           OR preparation_status IN ('QUEUED','RUNNING')
    ) THEN
        RAISE EXCEPTION 'VOD_ROLLBACK_REQUIRES_SOURCE_MIGRATION: prepared or pending sources exist'
            USING ERRCODE = '55000';
    END IF;
END $$;
-- +goose StatementEnd
DELETE FROM media_processing_jobs WHERE job_type='VOD_PREPARE';
ALTER TABLE media_processing_jobs DROP COLUMN vod_source_id,DROP COLUMN vod_revision,DROP COLUMN vod_claim_token,DROP COLUMN vod_lease_expires_at;
ALTER TABLE media_processing_jobs DROP CONSTRAINT media_processing_jobs_job_type_check;
ALTER TABLE media_processing_jobs ADD CONSTRAINT media_processing_jobs_job_type_check CHECK(job_type IN ('ARTWORK_CAPTURE','SCRUB_PREVIEW'));
ALTER TABLE playback_sources DROP COLUMN source_revision,DROP COLUMN pending_source_url_encrypted,DROP COLUMN pending_source_type,DROP COLUMN input_format,DROP COLUMN playback_format,DROP COLUMN preparation_status,DROP COLUMN preparation_error,DROP COLUMN prepared_object_key;
-- Keep widened source_type constraint: existing accepted inputs cannot be narrowed safely.
