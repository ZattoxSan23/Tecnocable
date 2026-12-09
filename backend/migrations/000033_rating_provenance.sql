-- +goose Up
ALTER TABLE movies
    ADD COLUMN age_rating_source TEXT NOT NULL DEFAULT 'UNVERIFIED',
    ADD COLUMN age_rating_country TEXT,
    ADD COLUMN age_rating_verified_at TIMESTAMPTZ,
    ADD COLUMN age_rating_legacy_published BOOLEAN;

ALTER TABLE series
    ADD COLUMN age_rating_source TEXT NOT NULL DEFAULT 'UNVERIFIED',
    ADD COLUMN age_rating_country TEXT,
    ADD COLUMN age_rating_verified_at TIMESTAMPTZ,
    ADD COLUMN age_rating_legacy_published BOOLEAN;

-- Older provider imports could have been defaulted to ATP without a certification.
-- Preserve their publication state for rollback and keep them out of catalog and playback
-- until an editor explicitly reviews their age rating and republishes them.
UPDATE movies SET age_rating_legacy_published = published, published = FALSE
WHERE UPPER(COALESCE(metadata_provider, '')) IN ('TMDB', 'OMDB')
  AND UPPER(BTRIM(age_rating)) IN ('ATP', 'APT', 'TP') AND published = TRUE;

UPDATE series SET age_rating_legacy_published = published, published = FALSE
WHERE UPPER(COALESCE(metadata_provider, '')) IN ('TMDB', 'OMDB')
  AND UPPER(BTRIM(age_rating)) IN ('ATP', 'APT', 'TP') AND published = TRUE;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION content_maturity_level(age_rating TEXT, is_adult BOOLEAN)
RETURNS SMALLINT
LANGUAGE SQL
IMMUTABLE
AS $$
    SELECT CASE
        WHEN COALESCE(is_adult, FALSE) THEN 18
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) IN ('ATP', 'APT', 'G', 'TP') THEN 0
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) IN ('7+', '+7') THEN 7
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) IN ('13+', '+13', 'PG-13') THEN 13
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) IN ('16+', '+16') THEN 16
        WHEN UPPER(BTRIM(COALESCE(age_rating, ''))) IN ('18+', '+18', 'R', 'NC-17') THEN 18
        -- UNRATED and unknown values fail closed.
        ELSE 18
    END;
$$;
-- +goose StatementEnd

-- +goose Down
UPDATE movies SET published = age_rating_legacy_published
WHERE age_rating_legacy_published IS NOT NULL AND age_rating_source = 'UNVERIFIED';
UPDATE series SET published = age_rating_legacy_published
WHERE age_rating_legacy_published IS NOT NULL AND age_rating_source = 'UNVERIFIED';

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

ALTER TABLE series
    DROP COLUMN age_rating_legacy_published,
    DROP COLUMN age_rating_verified_at,
    DROP COLUMN age_rating_country,
    DROP COLUMN age_rating_source;

ALTER TABLE movies
    DROP COLUMN age_rating_legacy_published,
    DROP COLUMN age_rating_verified_at,
    DROP COLUMN age_rating_country,
    DROP COLUMN age_rating_source;
