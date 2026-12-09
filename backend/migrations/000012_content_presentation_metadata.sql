-- +goose Up
ALTER TABLE movies ADD COLUMN IF NOT EXISTS content_advisories TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE series ADD COLUMN IF NOT EXISTS content_advisories TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS content_advisories TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE playback_sources ADD COLUMN IF NOT EXISTS video_resolution TEXT;
ALTER TABLE playback_sources ADD COLUMN IF NOT EXISTS dynamic_range TEXT;

-- +goose Down
ALTER TABLE playback_sources DROP COLUMN IF EXISTS dynamic_range;
ALTER TABLE playback_sources DROP COLUMN IF EXISTS video_resolution;
ALTER TABLE episodes DROP COLUMN IF EXISTS content_advisories;
ALTER TABLE series DROP COLUMN IF EXISTS content_advisories;
ALTER TABLE movies DROP COLUMN IF EXISTS content_advisories;
