-- +goose Up
ALTER TABLE profiles
    ADD COLUMN maturity_level SMALLINT NOT NULL DEFAULT 18;

UPDATE profiles
SET maturity_level = CASE WHEN profile_type = 'KIDS' THEN 7 ELSE 18 END;

ALTER TABLE profiles
    ADD CONSTRAINT profiles_maturity_level_check
        CHECK (maturity_level IN (0, 7, 13, 16, 18));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION content_maturity_level(age_rating TEXT, is_adult BOOLEAN)
RETURNS SMALLINT
LANGUAGE SQL
IMMUTABLE
AS $$
    SELECT CASE
        WHEN COALESCE(is_adult, FALSE) THEN 18
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) IN ('ATP', 'APT', 'G', 'TP') THEN 0
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) = '7+' THEN 7
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) IN ('13+', 'PG-13') THEN 13
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) = '16+' THEN 16
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) IN ('18+', 'R', 'NC-17') THEN 18
        ELSE 18
    END;
$$;
-- +goose StatementEnd

CREATE TABLE movie_profile_views (
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    movie_id UUID NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
    qualified_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (profile_id, movie_id)
);

CREATE TABLE movie_view_stats (
    movie_id UUID PRIMARY KEY REFERENCES movies(id) ON DELETE CASCADE,
    qualified_view_count BIGINT NOT NULL DEFAULT 0 CHECK (qualified_view_count >= 0),
    last_qualified_view_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX movie_view_stats_top_ten_idx
    ON movie_view_stats (qualified_view_count DESC, last_qualified_view_at DESC);

-- +goose Down
DROP INDEX IF EXISTS movie_view_stats_top_ten_idx;
DROP TABLE IF EXISTS movie_view_stats;
DROP TABLE IF EXISTS movie_profile_views;

ALTER TABLE profiles
    DROP CONSTRAINT IF EXISTS profiles_maturity_level_check,
    DROP COLUMN IF EXISTS maturity_level;

DROP FUNCTION IF EXISTS content_maturity_level(TEXT, BOOLEAN);
