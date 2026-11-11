-- +goose Up
ALTER TABLE movies ADD COLUMN IF NOT EXISTS trailer_preview_url text;
ALTER TABLE series ADD COLUMN IF NOT EXISTS trailer_preview_url text;

ALTER TABLE movies ADD CONSTRAINT movies_trailer_preview_url_https CHECK (trailer_preview_url IS NULL OR trailer_preview_url ~* '^https://[^[:space:]]+\.(mp4|m3u8)(\?[^[:space:]]*)?$');
ALTER TABLE series ADD CONSTRAINT series_trailer_preview_url_https CHECK (trailer_preview_url IS NULL OR trailer_preview_url ~* '^https://[^[:space:]]+\.(mp4|m3u8)(\?[^[:space:]]*)?$');

-- +goose Down
ALTER TABLE series DROP CONSTRAINT IF EXISTS series_trailer_preview_url_https;
ALTER TABLE movies DROP CONSTRAINT IF EXISTS movies_trailer_preview_url_https;
ALTER TABLE series DROP COLUMN IF EXISTS trailer_preview_url;
ALTER TABLE movies DROP COLUMN IF EXISTS trailer_preview_url;
