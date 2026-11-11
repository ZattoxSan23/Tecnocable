-- +goose Up
ALTER TABLE ad_delivery_policy DROP CONSTRAINT IF EXISTS ad_delivery_policy_interval_seconds_check;
ALTER TABLE ad_delivery_policy ADD CONSTRAINT ad_delivery_policy_interval_seconds_check
    CHECK (interval_seconds BETWEEN 300 AND 14400 AND interval_seconds % 300 = 0);

-- +goose Down
ALTER TABLE ad_delivery_policy DROP CONSTRAINT IF EXISTS ad_delivery_policy_interval_seconds_check;
-- A shorter saved interval remains valid on rollback. Restore the former
-- constraint manually only after moving the policy back to its old values.
