-- +goose Up
ALTER TABLE movies ADD COLUMN IF NOT EXISTS artwork_url TEXT;
ALTER TABLE channels ADD COLUMN IF NOT EXISTS artwork_url TEXT;
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS artwork_url TEXT;

-- +goose Down
ALTER TABLE episodes DROP COLUMN IF EXISTS artwork_url;
ALTER TABLE channels DROP COLUMN IF EXISTS artwork_url;
ALTER TABLE movies DROP COLUMN IF EXISTS artwork_url;
