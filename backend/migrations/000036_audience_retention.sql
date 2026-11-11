-- +goose Up
-- Hourly anonymous summaries survive the 90-day profile-detail window.
CREATE TABLE audience_section_archive (
 hour TIMESTAMPTZ NOT NULL,
 section TEXT NOT NULL,
 navigation_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
 visits BIGINT NOT NULL DEFAULT 0,
 PRIMARY KEY(hour,section)
);
CREATE TABLE audience_content_archive (
 hour TIMESTAMPTZ NOT NULL,
 content_type TEXT NOT NULL,
 content_id UUID NOT NULL,
 watched_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
 starts BIGINT NOT NULL DEFAULT 0,
 PRIMARY KEY(hour,content_type,content_id)
);

-- +goose Down
DROP TABLE audience_content_archive;
DROP TABLE audience_section_archive;
