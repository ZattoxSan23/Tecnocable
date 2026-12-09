-- +goose Up
CREATE TABLE content_subtitle_tracks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content_type TEXT NOT NULL CHECK (content_type IN ('CHANNEL', 'MOVIE', 'EPISODE')),
    content_id UUID NOT NULL,
    label TEXT NOT NULL CHECK (btrim(label) <> ''),
    language TEXT,
    asset_url TEXT NOT NULL,
    mime_type TEXT NOT NULL CHECK (mime_type IN ('text/vtt', 'application/ttml+xml')),
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    forced BOOLEAN NOT NULL DEFAULT FALSE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (content_type, content_id, label)
);

CREATE INDEX content_subtitle_tracks_content_idx
    ON content_subtitle_tracks (content_type, content_id, display_order)
    WHERE active = TRUE;

CREATE UNIQUE INDEX content_subtitle_tracks_single_default_idx
    ON content_subtitle_tracks (content_type, content_id)
    WHERE active = TRUE AND is_default = TRUE;

-- +goose Down
DROP TABLE IF EXISTS content_subtitle_tracks;
