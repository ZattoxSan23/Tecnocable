-- +goose Up
ALTER TABLE ad_campaigns
    DROP CONSTRAINT ad_campaigns_display_seconds_check,
    ADD CONSTRAINT ad_campaigns_display_seconds_check
        CHECK (display_seconds BETWEEN 3 AND 3600);

-- +goose Down
ALTER TABLE ad_campaigns
    DROP CONSTRAINT ad_campaigns_display_seconds_check,
    ADD CONSTRAINT ad_campaigns_display_seconds_check
        CHECK (display_seconds BETWEEN 3 AND 60);
