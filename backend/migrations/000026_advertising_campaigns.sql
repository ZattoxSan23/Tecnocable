-- +goose Up
CREATE TABLE ad_campaigns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 120),
    asset_id UUID NOT NULL REFERENCES assets(id),
    alt_text TEXT NOT NULL DEFAULT '',
    published BOOLEAN NOT NULL DEFAULT FALSE,
    placements TEXT[] NOT NULL CHECK (cardinality(placements) > 0),
    priority INTEGER NOT NULL DEFAULT 0,
    maturity_level INTEGER NOT NULL DEFAULT 0 CHECK (maturity_level IN (0,7,13,16,18)),
    starts_at TIMESTAMPTZ,
    ends_at TIMESTAMPTZ,
    timezone TEXT NOT NULL DEFAULT 'America/Lima',
    active_days SMALLINT[] NOT NULL DEFAULT '{}',
    daily_start_minute INTEGER NOT NULL DEFAULT 0 CHECK (daily_start_minute BETWEEN 0 AND 1439),
    daily_end_minute INTEGER NOT NULL DEFAULT 1440 CHECK (daily_end_minute BETWEEN 1 AND 1440 AND daily_end_minute > daily_start_minute),
    display_seconds INTEGER NOT NULL DEFAULT 10 CHECK (display_seconds BETWEEN 3 AND 60),
    repeat_after_seconds INTEGER NOT NULL DEFAULT 300 CHECK (repeat_after_seconds BETWEEN 60 AND 86400),
    created_by UUID REFERENCES admin_users(id),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (ends_at IS NULL OR starts_at IS NULL OR ends_at > starts_at)
);
CREATE INDEX ad_campaigns_active_idx ON ad_campaigns(published, starts_at, ends_at) WHERE archived_at IS NULL;

CREATE TABLE ad_campaign_targets (
    campaign_id UUID NOT NULL REFERENCES ad_campaigns(id) ON DELETE CASCADE,
    target_type TEXT NOT NULL CHECK (target_type IN ('GLOBAL','SECTION','CHANNEL','MOVIE','SERIES','SEASON','EPISODE')),
    target_id UUID,
    section TEXT,
    PRIMARY KEY (campaign_id, target_type, target_id, section),
    CHECK ((target_type='GLOBAL' AND target_id IS NULL AND section IS NULL) OR (target_type='SECTION' AND target_id IS NULL AND section IN ('HOME','MOVIES','SERIES','CHANNELS','MY_LIST')) OR (target_type NOT IN ('GLOBAL','SECTION') AND target_id IS NOT NULL AND section IS NULL))
);
CREATE INDEX ad_campaign_targets_lookup_idx ON ad_campaign_targets(target_type, target_id);

-- +goose Down
DROP TABLE ad_campaign_targets;
DROP TABLE ad_campaigns;
