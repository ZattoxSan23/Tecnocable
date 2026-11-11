-- +goose Up
ALTER TABLE ad_delivery_policy ADD COLUMN default_parts integer NOT NULL DEFAULT 4 CHECK(default_parts BETWEEN 1 AND 8);
ALTER TABLE ad_inventory_hours ADD COLUMN capacity_parts integer NOT NULL DEFAULT 4 CHECK(capacity_parts BETWEEN 1 AND 8);
ALTER TABLE ad_inventory_hours ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE ad_inventory_slots DROP CONSTRAINT ad_inventory_slots_slot_check;
ALTER TABLE ad_inventory_slots ADD CONSTRAINT ad_inventory_slots_slot_check CHECK(slot BETWEEN 1 AND 8);
CREATE TABLE ad_commercial_requests (
 request_id uuid PRIMARY KEY,
 action text NOT NULL,
 payload jsonb NOT NULL,
 subject_id uuid,
 created_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE ad_orders ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE ad_orders ADD COLUMN request_id uuid UNIQUE;
ALTER TABLE ad_orders ADD COLUMN allowed_hours timestamptz[];
-- +goose Down
ALTER TABLE ad_orders DROP COLUMN allowed_hours, DROP COLUMN request_id, DROP COLUMN version;
DROP TABLE ad_commercial_requests;
ALTER TABLE ad_inventory_slots DROP CONSTRAINT ad_inventory_slots_slot_check;
ALTER TABLE ad_inventory_slots ADD CONSTRAINT ad_inventory_slots_slot_check CHECK(slot BETWEEN 1 AND 4);
ALTER TABLE ad_inventory_hours DROP COLUMN version, DROP COLUMN capacity_parts;
ALTER TABLE ad_delivery_policy DROP COLUMN default_parts;
