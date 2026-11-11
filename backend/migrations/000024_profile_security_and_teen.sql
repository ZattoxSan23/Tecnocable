-- +goose Up
ALTER TABLE profiles DROP CONSTRAINT IF EXISTS profiles_profile_type_check;
ALTER TABLE profiles ADD CONSTRAINT profiles_profile_type_check CHECK (profile_type IN ('ADULT','TEEN','KIDS'));
ALTER TABLE profiles ADD COLUMN IF NOT EXISTS display_order INTEGER NOT NULL DEFAULT 0;
ALTER TABLE profiles ADD COLUMN IF NOT EXISTS enabled BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE profile_templates DROP CONSTRAINT IF EXISTS profile_templates_profile_type_check;
ALTER TABLE profile_templates ADD CONSTRAINT profile_templates_profile_type_check CHECK (profile_type IN ('ADULT','TEEN','KIDS'));
ALTER TABLE profile_templates DROP CONSTRAINT IF EXISTS profile_templates_check;
ALTER TABLE profile_templates ADD CONSTRAINT profile_templates_maturity_check CHECK (profile_type = 'ADULT' OR maturity_level < 18);

CREATE TABLE profile_pins (
    profile_id UUID PRIMARY KEY REFERENCES profiles(id) ON DELETE CASCADE,
    pin_hash TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS profile_pins;
ALTER TABLE profile_templates DROP CONSTRAINT IF EXISTS profile_templates_maturity_check;
ALTER TABLE profile_templates ADD CONSTRAINT profile_templates_check CHECK (profile_type = 'ADULT' OR maturity_level < 18);
ALTER TABLE profile_templates DROP CONSTRAINT IF EXISTS profile_templates_profile_type_check;
ALTER TABLE profile_templates ADD CONSTRAINT profile_templates_profile_type_check CHECK (profile_type IN ('ADULT','KIDS'));
ALTER TABLE profiles DROP COLUMN IF EXISTS enabled;
ALTER TABLE profiles DROP COLUMN IF EXISTS display_order;
ALTER TABLE profiles DROP CONSTRAINT IF EXISTS profiles_profile_type_check;
ALTER TABLE profiles ADD CONSTRAINT profiles_profile_type_check CHECK (profile_type IN ('ADULT','KIDS'));
