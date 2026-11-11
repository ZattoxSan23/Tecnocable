-- +goose Up
CREATE TABLE metadata_response_cache (
    cache_key text PRIMARY KEY,
    status integer NOT NULL,
    body bytea NOT NULL,
    fetched_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX metadata_response_cache_expiry ON metadata_response_cache(expires_at);

-- +goose Down
DROP TABLE metadata_response_cache;
