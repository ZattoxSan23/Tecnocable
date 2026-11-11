-- +goose Up
ALTER TABLE refresh_tokens ADD COLUMN session_id UUID;
UPDATE refresh_tokens SET session_id = id WHERE session_id IS NULL;
ALTER TABLE refresh_tokens ALTER COLUMN session_id SET NOT NULL;

-- +goose Down
ALTER TABLE refresh_tokens DROP COLUMN session_id;
