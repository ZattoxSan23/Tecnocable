-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_ref TEXT NOT NULL,
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 40),
    profile_type TEXT NOT NULL CHECK (profile_type IN ('ADULT', 'KIDS')),
    avatar_key TEXT NOT NULL DEFAULT '',
    is_principal BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX profiles_customer_ref_idx ON profiles(customer_ref);
CREATE UNIQUE INDEX profiles_one_principal_per_customer_idx
    ON profiles(customer_ref) WHERE is_principal;

CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_ref TEXT NOT NULL,
    token_hash BYTEA NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    replaced_by UUID REFERENCES refresh_tokens(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_customer_ref_idx ON refresh_tokens(customer_ref);

CREATE TABLE assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    object_key TEXT NOT NULL UNIQUE,
    media_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    is_adult BOOLEAN NOT NULL DEFAULT FALSE,
    display_order INTEGER NOT NULL DEFAULT 0,
    published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE playback_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_type TEXT NOT NULL CHECK (source_type IN ('HLS', 'MP4', 'AVI')),
    source_url_encrypted BYTEA NOT NULL,
    source_host TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    validation_status TEXT NOT NULL DEFAULT 'PENDING'
        CHECK (validation_status IN ('PENDING', 'VALID', 'INVALID', 'UNSUPPORTED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE channels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL REFERENCES categories(id),
    playback_source_id UUID REFERENCES playback_sources(id),
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    logo_asset_id UUID REFERENCES assets(id),
    age_rating TEXT NOT NULL,
    is_adult BOOLEAN NOT NULL DEFAULT FALSE,
    featured BOOLEAN NOT NULL DEFAULT FALSE,
    priority INTEGER NOT NULL DEFAULT 0,
    publish_from TIMESTAMPTZ,
    publish_until TIMESTAMPTZ,
    published BOOLEAN NOT NULL DEFAULT FALSE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (publish_until IS NULL OR publish_from IS NULL OR publish_until > publish_from)
);

CREATE TABLE movies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    playback_source_id UUID REFERENCES playback_sources(id),
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    synopsis TEXT NOT NULL DEFAULT '',
    age_rating TEXT NOT NULL,
    duration_seconds BIGINT CHECK (duration_seconds IS NULL OR duration_seconds >= 0),
    release_year INTEGER CHECK (release_year IS NULL OR release_year >= 1888),
    genres TEXT[] NOT NULL DEFAULT '{}',
    cast_members TEXT[] NOT NULL DEFAULT '{}',
    director TEXT,
    poster_asset_id UUID REFERENCES assets(id),
    backdrop_asset_id UUID REFERENCES assets(id),
    is_adult BOOLEAN NOT NULL DEFAULT FALSE,
    featured BOOLEAN NOT NULL DEFAULT FALSE,
    priority INTEGER NOT NULL DEFAULT 0,
    publish_from TIMESTAMPTZ,
    publish_until TIMESTAMPTZ,
    published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (publish_until IS NULL OR publish_from IS NULL OR publish_until > publish_from)
);

CREATE TABLE series (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    synopsis TEXT NOT NULL DEFAULT '',
    age_rating TEXT NOT NULL,
    release_year INTEGER CHECK (release_year IS NULL OR release_year >= 1888),
    genres TEXT[] NOT NULL DEFAULT '{}',
    cast_members TEXT[] NOT NULL DEFAULT '{}',
    poster_asset_id UUID REFERENCES assets(id),
    backdrop_asset_id UUID REFERENCES assets(id),
    is_adult BOOLEAN NOT NULL DEFAULT FALSE,
    featured BOOLEAN NOT NULL DEFAULT FALSE,
    priority INTEGER NOT NULL DEFAULT 0,
    publish_from TIMESTAMPTZ,
    publish_until TIMESTAMPTZ,
    published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (publish_until IS NULL OR publish_from IS NULL OR publish_until > publish_from)
);

CREATE TABLE seasons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    series_id UUID NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    season_number INTEGER NOT NULL CHECK (season_number >= 0),
    title TEXT,
    display_order INTEGER NOT NULL DEFAULT 0,
    UNIQUE(series_id, season_number)
);

CREATE TABLE episodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    season_id UUID NOT NULL REFERENCES seasons(id) ON DELETE CASCADE,
    playback_source_id UUID REFERENCES playback_sources(id),
    episode_number INTEGER NOT NULL CHECK (episode_number >= 0),
    title TEXT NOT NULL,
    synopsis TEXT NOT NULL DEFAULT '',
    duration_seconds BIGINT CHECK (duration_seconds IS NULL OR duration_seconds >= 0),
    thumbnail_asset_id UUID REFERENCES assets(id),
    is_adult BOOLEAN NOT NULL DEFAULT FALSE,
    published BOOLEAN NOT NULL DEFAULT FALSE,
    display_order INTEGER NOT NULL DEFAULT 0,
    UNIQUE(season_id, episode_number)
);

CREATE TABLE favorites (
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    content_type TEXT NOT NULL CHECK (content_type IN ('CHANNEL', 'MOVIE', 'SERIES')),
    content_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY(profile_id, content_type, content_id)
);

CREATE TABLE playback_progress (
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    content_type TEXT NOT NULL CHECK (content_type IN ('MOVIE', 'EPISODE')),
    content_id UUID NOT NULL,
    position_seconds BIGINT NOT NULL CHECK (position_seconds >= 0),
    duration_seconds BIGINT NOT NULL CHECK (duration_seconds > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY(profile_id, content_type, content_id)
);

CREATE TABLE parental_pins (
    customer_ref TEXT PRIMARY KEY,
    pin_hash TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE admin_users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('ADMIN', 'EDITOR')),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE admin_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_user_id UUID NOT NULL REFERENCES admin_users(id),
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    request_id TEXT NOT NULL,
    details JSONB NOT NULL DEFAULT '{}',
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX admin_audit_logs_occurred_at_idx ON admin_audit_logs(occurred_at DESC);

-- +goose Down
DROP TABLE admin_audit_logs;
DROP TABLE admin_users;
DROP TABLE parental_pins;
DROP TABLE playback_progress;
DROP TABLE favorites;
DROP TABLE episodes;
DROP TABLE seasons;
DROP TABLE series;
DROP TABLE movies;
DROP TABLE channels;
DROP TABLE playback_sources;
DROP TABLE categories;
DROP TABLE assets;
DROP TABLE refresh_tokens;
DROP TABLE profiles;
