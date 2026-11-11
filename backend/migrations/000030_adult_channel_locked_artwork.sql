-- +goose Up
ALTER TABLE channels ADD COLUMN IF NOT EXISTS locked_artwork_url TEXT;
-- Existing adult channels must be recaptured so the public catalog does not
-- fall back to an unprocessed original after deployment.
UPDATE channels SET last_thumbnail_success_at = NULL WHERE is_adult = TRUE;

-- +goose Down
ALTER TABLE channels DROP COLUMN IF EXISTS locked_artwork_url;
