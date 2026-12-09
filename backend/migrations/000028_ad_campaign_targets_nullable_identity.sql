-- +goose Up
-- GLOBAL and SECTION targets intentionally have no UUID. A composite primary
-- key makes every member NOT NULL, so use a nullable-aware unique identity.
ALTER TABLE ad_campaign_targets
    DROP CONSTRAINT ad_campaign_targets_pkey;

ALTER TABLE ad_campaign_targets
    ADD CONSTRAINT ad_campaign_targets_identity_key
    UNIQUE NULLS NOT DISTINCT (campaign_id, target_type, target_id, section);

-- +goose Down
ALTER TABLE ad_campaign_targets
    DROP CONSTRAINT ad_campaign_targets_identity_key;

ALTER TABLE ad_campaign_targets
    ADD CONSTRAINT ad_campaign_targets_pkey
    PRIMARY KEY (campaign_id, target_type, target_id, section);
