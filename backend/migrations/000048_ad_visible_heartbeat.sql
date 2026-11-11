-- +goose Up
ALTER TABLE ad_delivery_opportunities ADD COLUMN last_visible_at timestamptz;
CREATE INDEX ad_opportunity_recent_visible_idx ON ad_delivery_opportunities(order_id,last_visible_at) WHERE last_visible_at IS NOT NULL;

-- +goose Down
DROP INDEX ad_opportunity_recent_visible_idx;
ALTER TABLE ad_delivery_opportunities DROP COLUMN last_visible_at;
