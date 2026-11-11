-- +goose Up
CREATE TABLE IF NOT EXISTS adult_profile_pins (
    profile_id UUID PRIMARY KEY REFERENCES profiles(id) ON DELETE CASCADE,
    pin_hash TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- The unique principal index guarantees at most one principal per account.
-- Accounts with no principal ADULT remain unconfigured and cannot obtain 18+ grants.
INSERT INTO adult_profile_pins (profile_id, pin_hash, updated_at)
SELECT p.id, old.pin_hash, old.updated_at
FROM parental_pins old
JOIN profiles p ON p.customer_ref = old.customer_ref
WHERE p.is_principal = TRUE AND p.profile_type = 'ADULT'
ON CONFLICT (profile_id) DO UPDATE
SET pin_hash=EXCLUDED.pin_hash, updated_at=EXCLUDED.updated_at;

-- +goose StatementBegin
DO $$
DECLARE skipped BIGINT;
BEGIN
    SELECT count(*) INTO skipped FROM parental_pins old
    WHERE NOT EXISTS (
        SELECT 1 FROM profiles p
        WHERE p.customer_ref = old.customer_ref AND p.is_principal = TRUE AND p.profile_type = 'ADULT'
    );
    IF skipped > 0 THEN
        RAISE WARNING '% legacy parental PIN accounts have no principal ADULT; hashes retained in parental_pins only', skipped;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Retain profile PIN hashes during a code rollback. Reapplying Up reconciles
-- the principal from parental_pins, which the new backend keeps synchronized.
SELECT 1;
