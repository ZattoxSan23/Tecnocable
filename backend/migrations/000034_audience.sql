-- +goose Up
CREATE TABLE audience_profile_clock (
 profile_id UUID PRIMARY KEY REFERENCES profiles(id) ON DELETE CASCADE,
 customer_ref TEXT NOT NULL,
 watched_seconds DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (watched_seconds >= 0),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 last_credit_at TIMESTAMPTZ
);
CREATE TABLE audience_sessions (
 session_id UUID PRIMARY KEY,
 customer_ref TEXT NOT NULL,
 profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
 content_type TEXT CHECK (content_type IN ('CHANNEL','MOVIE','EPISODE')),
 content_id UUID,
 section TEXT CHECK (section IN ('HOME','MOVIES','SERIES','CHANNELS','MY_LIST','SEARCH')),
 state TEXT NOT NULL DEFAULT 'STOPPED' CHECK (state IN ('PLAYING','PAUSED','BUFFERING','BROWSING','STOPPED','BACKGROUND')),
 foreground BOOLEAN NOT NULL DEFAULT FALSE,
 closed BOOLEAN NOT NULL DEFAULT FALSE,
 last_sequence BIGINT NOT NULL DEFAULT 0,
 elapsed_realtime_ms BIGINT NOT NULL DEFAULT 0,
 watched_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
 continuous_playing_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
 play_started BOOLEAN NOT NULL DEFAULT FALSE,
 lease_expires_at TIMESTAMPTZ,
 started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK ((content_type IS NULL) = (content_id IS NULL))
);
CREATE INDEX audience_sessions_live_idx ON audience_sessions(updated_at DESC) WHERE foreground;
CREATE INDEX audience_sessions_updated_idx ON audience_sessions(updated_at);
CREATE INDEX audience_sessions_profile_idx ON audience_sessions(profile_id,updated_at DESC);

CREATE TABLE audience_hourly (
 hour TIMESTAMPTZ PRIMARY KEY,
 watched_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
 starts BIGINT NOT NULL DEFAULT 0
);
CREATE TABLE audience_hourly_profiles (
 hour TIMESTAMPTZ NOT NULL,
 profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
 PRIMARY KEY(hour,profile_id)
);
CREATE TABLE audience_section_hourly (
 hour TIMESTAMPTZ NOT NULL,
 section TEXT NOT NULL,
 profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
 navigation_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
 visits BIGINT NOT NULL DEFAULT 0,
 PRIMARY KEY(hour,section,profile_id)
);
CREATE TABLE audience_content_hourly (
 hour TIMESTAMPTZ NOT NULL,
 content_type TEXT NOT NULL,
 content_id UUID NOT NULL,
 profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
 watched_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
 starts BIGINT NOT NULL DEFAULT 0,
 PRIMARY KEY(hour,content_type,content_id,profile_id)
);
CREATE INDEX audience_content_hourly_content_idx ON audience_content_hourly(content_type,content_id,hour);

CREATE TABLE audience_presence_samples (
 minute TIMESTAMPTZ PRIMARY KEY,
 sampled_at TIMESTAMPTZ NOT NULL,
 playing_profiles INTEGER NOT NULL,
 playing_accounts INTEGER NOT NULL,
 playing_sessions INTEGER NOT NULL,
 browsing_profiles INTEGER NOT NULL,
 paused_sessions INTEGER NOT NULL,
 buffering_sessions INTEGER NOT NULL,
 channel_profiles INTEGER NOT NULL,
 movie_profiles INTEGER NOT NULL,
 episode_profiles INTEGER NOT NULL
);

-- +goose Down
DROP TABLE audience_presence_samples;
DROP TABLE audience_content_hourly;
DROP TABLE audience_section_hourly;
DROP TABLE audience_hourly_profiles;
DROP TABLE audience_hourly;
DROP TABLE audience_sessions;
DROP TABLE audience_profile_clock;
