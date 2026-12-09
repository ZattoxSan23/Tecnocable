-- +goose Up
ALTER TABLE refresh_tokens ADD COLUMN used_at TIMESTAMPTZ;
CREATE INDEX refresh_tokens_active_hash_idx ON refresh_tokens(token_hash) WHERE used_at IS NULL;

-- +goose Down
DROP INDEX refresh_tokens_active_hash_idx;
ALTER TABLE refresh_tokens DROP COLUMN used_at;
