-- +goose Up
CREATE TABLE parental_settings (
    customer_ref TEXT PRIMARY KEY,
    adult_content_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    lock_adult_profile BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE profile_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9-]{1,40}$'),
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 40),
    profile_type TEXT NOT NULL CHECK (profile_type IN ('ADULT', 'KIDS')),
    maturity_level SMALLINT NOT NULL CHECK (maturity_level IN (0, 7, 13, 16, 18)),
    avatar_key TEXT NOT NULL CHECK (avatar_key IN ('cyan','blue','violet','orange','green')),
    display_order INTEGER NOT NULL DEFAULT 0,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (profile_type = 'ADULT' OR maturity_level < 18)
);

INSERT INTO profile_templates(slug,name,profile_type,maturity_level,avatar_key,display_order)
VALUES
  ('adulto','Adulto','ADULT',18,'violet',10),
  ('adolescente','Adolescente','KIDS',16,'blue',20),
  ('ninos','Niños','KIDS',7,'green',30)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO categories(slug,name,is_adult,display_order,published)
VALUES ('adultos','Adultos',TRUE,9990,FALSE)
ON CONFLICT (slug) DO UPDATE SET is_adult=TRUE, updated_at=now();

-- +goose Down
DROP TABLE IF EXISTS profile_templates;
DROP TABLE IF EXISTS parental_settings;
