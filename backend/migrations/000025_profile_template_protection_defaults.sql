-- +goose Up
ALTER TABLE profile_templates ADD COLUMN adult_content_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE profile_templates ADD COLUMN requires_adult_pin BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE profile_templates ADD COLUMN requires_profile_pin BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE profile_templates ADD CONSTRAINT profile_templates_adult_defaults_check CHECK (profile_type = 'ADULT' OR (adult_content_enabled = FALSE AND requires_adult_pin = FALSE));

-- +goose Down
ALTER TABLE profile_templates DROP CONSTRAINT IF EXISTS profile_templates_adult_defaults_check;
ALTER TABLE profile_templates DROP COLUMN IF EXISTS requires_profile_pin;
ALTER TABLE profile_templates DROP COLUMN IF EXISTS requires_adult_pin;
ALTER TABLE profile_templates DROP COLUMN IF EXISTS adult_content_enabled;
