-- +goose Up
ALTER TABLE movies ADD COLUMN IF NOT EXISTS metadata_provider TEXT;
ALTER TABLE movies ADD COLUMN IF NOT EXISTS metadata_provider_id TEXT;
ALTER TABLE movies ADD COLUMN IF NOT EXISTS provider_rating NUMERIC(3,1);
ALTER TABLE movies ADD COLUMN IF NOT EXISTS provider_vote_count BIGINT;
CREATE UNIQUE INDEX IF NOT EXISTS movies_metadata_provider_id_unique
    ON movies(metadata_provider, metadata_provider_id)
    WHERE metadata_provider IS NOT NULL AND metadata_provider_id IS NOT NULL;

ALTER TABLE series ADD COLUMN IF NOT EXISTS metadata_provider TEXT;
ALTER TABLE series ADD COLUMN IF NOT EXISTS metadata_provider_id TEXT;
ALTER TABLE series ADD COLUMN IF NOT EXISTS provider_rating NUMERIC(3,1);
ALTER TABLE series ADD COLUMN IF NOT EXISTS provider_vote_count BIGINT;
CREATE UNIQUE INDEX IF NOT EXISTS series_metadata_provider_id_unique
    ON series(metadata_provider, metadata_provider_id)
    WHERE metadata_provider IS NOT NULL AND metadata_provider_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS series_metadata_provider_id_unique;
ALTER TABLE series DROP COLUMN IF EXISTS provider_vote_count;
ALTER TABLE series DROP COLUMN IF EXISTS provider_rating;
ALTER TABLE series DROP COLUMN IF EXISTS metadata_provider_id;
ALTER TABLE series DROP COLUMN IF EXISTS metadata_provider;
DROP INDEX IF EXISTS movies_metadata_provider_id_unique;
ALTER TABLE movies DROP COLUMN IF EXISTS provider_vote_count;
ALTER TABLE movies DROP COLUMN IF EXISTS provider_rating;
ALTER TABLE movies DROP COLUMN IF EXISTS metadata_provider_id;
ALTER TABLE movies DROP COLUMN IF EXISTS metadata_provider;
