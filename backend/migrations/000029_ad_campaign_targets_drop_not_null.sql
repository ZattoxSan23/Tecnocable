-- +goose Up
-- PostgreSQL keeps NOT NULL flags that were implied by the former primary key.
-- GLOBAL and SECTION targets deliberately use null dimensions.
ALTER TABLE ad_campaign_targets
    ALTER COLUMN target_id DROP NOT NULL,
    ALTER COLUMN section DROP NOT NULL;
