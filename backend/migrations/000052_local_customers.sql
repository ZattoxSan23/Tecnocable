-- +goose Up
CREATE TABLE local_customers (
    dni TEXT PRIMARY KEY CHECK (dni ~ '^[0-9]{8}$'),
    customer_ref TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL CHECK (char_length(display_name) BETWEEN 2 AND 80),
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE local_customers;
