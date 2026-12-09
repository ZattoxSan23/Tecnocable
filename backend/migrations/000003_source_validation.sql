-- +goose Up
ALTER TABLE playback_sources ADD COLUMN IF NOT EXISTS validation_http_status INTEGER;
ALTER TABLE playback_sources ADD COLUMN IF NOT EXISTS validation_latency_ms BIGINT;
ALTER TABLE playback_sources ADD COLUMN IF NOT EXISTS last_validated_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE playback_sources DROP COLUMN IF EXISTS last_validated_at;
ALTER TABLE playback_sources DROP COLUMN IF EXISTS validation_latency_ms;
ALTER TABLE playback_sources DROP COLUMN IF EXISTS validation_http_status;
