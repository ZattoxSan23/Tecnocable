-- +goose Up
CREATE TABLE metadata_search_items (
    kind text NOT NULL CHECK (kind IN ('movie', 'series')),
    provider text NOT NULL,
    provider_id text NOT NULL,
    title text NOT NULL,
    payload jsonb NOT NULL,
    saved_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (kind, provider, provider_id)
);
CREATE INDEX metadata_search_items_title_idx ON metadata_search_items(kind, lower(title));

-- +goose Down
DROP TABLE metadata_search_items;
