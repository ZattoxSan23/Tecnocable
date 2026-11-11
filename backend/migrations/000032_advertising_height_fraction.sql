-- +goose Up
ALTER TABLE ad_campaigns
    ADD COLUMN height_fraction DOUBLE PRECISION NOT NULL DEFAULT 0.125
        CHECK (height_fraction BETWEEN 0.08 AND 0.25);

-- +goose Down
ALTER TABLE ad_campaigns DROP COLUMN height_fraction;
