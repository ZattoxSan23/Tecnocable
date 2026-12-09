-- +goose Up
CREATE TABLE customer_service_state (
    customer_ref TEXT PRIMARY KEY REFERENCES local_customers(customer_ref) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('ACTIVE', 'SUSPENDED', 'CANCELLED')),
    expires_at TIMESTAMPTZ NOT NULL,
    extra_screens INTEGER NOT NULL DEFAULT 0 CHECK (extra_screens BETWEEN 0 AND 20),
    extra_screens_expires_at TIMESTAMPTZ,
    revision BIGINT NOT NULL CHECK (revision > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (extra_screens = 0 OR extra_screens_expires_at IS NOT NULL)
);

-- +goose Down
DROP TABLE customer_service_state;
