-- +goose Up
CREATE TABLE trailer_sessions (
 session_id UUID PRIMARY KEY,
 customer_ref TEXT NOT NULL,
 profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
 content_type TEXT NOT NULL CHECK(content_type IN ('MOVIE','SERIES')),
 content_id UUID NOT NULL,
 provider TEXT NOT NULL CHECK(provider IN ('DIRECT','YOUTUBE')),
 video_reference TEXT NOT NULL,
 opened_at TIMESTAMPTZ NOT NULL,
 started_at TIMESTAMPTZ,
 ended_at TIMESTAMPTZ,
 error_at TIMESTAMPTZ,
 error_code TEXT
);
CREATE INDEX trailer_sessions_retention ON trailer_sessions(opened_at);
-- +goose Down
DROP TABLE trailer_sessions;
