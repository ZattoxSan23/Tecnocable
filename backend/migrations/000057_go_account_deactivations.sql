-- +goose Up
-- Keep the account for contractual operations, but prevent streaming access and
-- automated reactivation. An erasure request is separate and requires review.
CREATE TABLE go_account_deactivations (
    customer_ref TEXT PRIMARY KEY REFERENCES local_customers(customer_ref) ON DELETE CASCADE,
    deactivated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    erasure_requested_at TIMESTAMPTZ
);

-- +goose Down
-- Dropping the markers could silently reactivate accounts on the next PHP sync.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION '000057 cannot be rolled back without a reviewed account restoration plan'; END $$;
-- +goose StatementEnd
