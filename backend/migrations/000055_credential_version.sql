-- +goose Up
ALTER TABLE local_customers ADD COLUMN credential_version BIGINT NOT NULL DEFAULT 0 CHECK (credential_version >= 0);
ALTER TABLE refresh_tokens ADD COLUMN credential_version BIGINT NOT NULL DEFAULT 0 CHECK (credential_version >= 0);
CREATE INDEX refresh_tokens_customer_unrevoked_idx ON refresh_tokens(customer_ref) WHERE revoked_at IS NULL;

-- +goose Down
DROP INDEX refresh_tokens_customer_unrevoked_idx;
ALTER TABLE refresh_tokens DROP COLUMN credential_version;
ALTER TABLE local_customers DROP COLUMN credential_version;
