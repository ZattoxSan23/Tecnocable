-- +goose Up
ALTER TABLE local_customers ADD COLUMN username TEXT;
UPDATE local_customers SET username=dni;
ALTER TABLE local_customers ALTER COLUMN username SET NOT NULL;
ALTER TABLE local_customers ADD CONSTRAINT local_customers_username_format CHECK (char_length(username) BETWEEN 1 AND 128 AND username=btrim(username));
ALTER TABLE local_customers ADD CONSTRAINT local_customers_username_key UNIQUE(username);
ALTER TABLE local_customers DROP CONSTRAINT local_customers_pkey;
ALTER TABLE local_customers ADD PRIMARY KEY(customer_ref);
CREATE INDEX local_customers_dni_idx ON local_customers(dni);
ALTER TABLE local_customers ADD COLUMN managed_by_php BOOLEAN NOT NULL DEFAULT FALSE;
-- Local registrations use the reserved local-customer- prefix. Review any historical
-- PHP references with this prefix before applying the migration.
UPDATE local_customers SET managed_by_php=TRUE
WHERE customer_ref IN (SELECT customer_ref FROM customer_service_state)
  AND customer_ref NOT LIKE 'local-customer-%';
ALTER TABLE customer_service_state ALTER COLUMN expires_at DROP NOT NULL;
CREATE TABLE customer_service_sync_audit (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_ref TEXT NOT NULL REFERENCES local_customers(customer_ref) ON DELETE CASCADE,
    revision BIGINT NOT NULL,
    status TEXT NOT NULL,
    extra_screens INTEGER NOT NULL,
    synced_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(customer_ref, revision)
);
CREATE INDEX customer_service_sync_audit_ref_time_idx ON customer_service_sync_audit(customer_ref, synced_at DESC);

-- +goose Down
-- A rollback requires a reviewed data migration after accounts share a DNI.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '000056 cannot be rolled back automatically: review duplicate DNIs and service ownership first'; END $$;
-- +goose StatementEnd
