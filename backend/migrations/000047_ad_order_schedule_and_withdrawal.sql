-- +goose Up
ALTER TABLE ad_orders ADD COLUMN schedule_rule jsonb;
ALTER TABLE ad_orders ADD COLUMN withdrawn_at timestamptz;
ALTER TABLE ad_orders ADD COLUMN withdrawn_by text;
CREATE INDEX ad_orders_visible_idx ON ad_orders(created_at DESC) WHERE withdrawn_at IS NULL;

-- +goose Down
DROP INDEX ad_orders_visible_idx;
ALTER TABLE ad_orders DROP COLUMN withdrawn_by, DROP COLUMN withdrawn_at, DROP COLUMN schedule_rule;
