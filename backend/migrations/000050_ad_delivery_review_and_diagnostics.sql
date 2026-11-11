-- +goose Up
ALTER TABLE ad_orders
    ADD COLUMN delivery_terms jsonb,
    ADD COLUMN delivery_terms_reviewed_at timestamptz,
    ADD COLUMN delivery_terms_reviewed_by text;

CREATE TABLE ad_delivery_evaluations (
    cycle_id uuid NOT NULL,
    hour timestamptz NOT NULL,
    order_id uuid REFERENCES ad_orders(id) ON DELETE SET NULL,
    slot_number smallint,
    reason text NOT NULL,
    first_evaluated_at timestamptz NOT NULL,
    last_evaluated_at timestamptz NOT NULL,
    PRIMARY KEY (cycle_id, hour)
);
CREATE INDEX ad_delivery_evaluations_order_hour ON ad_delivery_evaluations(order_id, hour);
CREATE INDEX ad_delivery_evaluations_retention ON ad_delivery_evaluations(last_evaluated_at);

-- +goose Down
DROP TABLE ad_delivery_evaluations;
ALTER TABLE ad_orders
    DROP COLUMN delivery_terms_reviewed_by,
    DROP COLUMN delivery_terms_reviewed_at,
    DROP COLUMN delivery_terms;
