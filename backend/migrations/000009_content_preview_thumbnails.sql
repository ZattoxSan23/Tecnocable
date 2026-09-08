-- +goose Up
CREATE TABLE content_preview_thumbnails (
    content_type TEXT NOT NULL CHECK (content_type IN ('MOVIE', 'EPISODE')),
    content_id UUID NOT NULL,
    vtt_url TEXT NOT NULL,
    interval_seconds INTEGER NOT NULL CHECK (interval_seconds > 0),
    tile_width INTEGER NOT NULL CHECK (tile_width > 0),
    tile_height INTEGER NOT NULL CHECK (tile_height > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (content_type, content_id)
);

-- +goose Down
DROP TABLE IF EXISTS content_preview_thumbnails;
