-- +goose Up
CREATE TABLE ad_delivery_policy (
 id boolean PRIMARY KEY DEFAULT true CHECK(id), version integer NOT NULL DEFAULT 1,
 interval_seconds integer NOT NULL DEFAULT 3600 CHECK(interval_seconds IN (3600,7200,10800,14400)),
 entry_grace_seconds integer NOT NULL DEFAULT 60 CHECK(entry_grace_seconds BETWEEN 30 AND 300),
 enabled boolean NOT NULL DEFAULT true, updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO ad_delivery_policy(id) VALUES(true);
CREATE TABLE ad_orders (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), campaign_id uuid NOT NULL REFERENCES ad_campaigns(id),
 name text NOT NULL, advertiser text NOT NULL, mode text NOT NULL CHECK(mode IN ('SHARE','IMPRESSIONS','REACH')),
 goal bigint NOT NULL DEFAULT 0, status text NOT NULL CHECK(status IN ('DRAFT','ACTIVE','PAUSED','CANCELED','COMPLETED')),
 starts_at timestamptz NOT NULL, ends_at timestamptz NOT NULL CHECK(ends_at>starts_at),
 pace text NOT NULL CHECK(pace IN ('ASAP','EVEN')), per_profile_cap integer NOT NULL DEFAULT 0 CHECK(per_profile_cap>=0),
 price_minor bigint NOT NULL DEFAULT 0 CHECK(price_minor>=0), currency text NOT NULL DEFAULT 'PEN' CHECK(currency='PEN'),
 confirmed bigint NOT NULL DEFAULT 0 CHECK(confirmed>=0), reserved bigint NOT NULL DEFAULT 0 CHECK(reserved>=0),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK ((mode='SHARE' AND goal=0) OR (mode<>'SHARE' AND goal>0 AND confirmed+reserved<=goal))
);
CREATE INDEX ad_orders_delivery_idx ON ad_orders(status,starts_at,ends_at);
CREATE TABLE ad_inventory_hours(hour timestamptz PRIMARY KEY, next_slot bigint NOT NULL DEFAULT 0);
CREATE TABLE ad_inventory_slots (
 hour timestamptz NOT NULL REFERENCES ad_inventory_hours(hour),slot integer NOT NULL CHECK(slot BETWEEN 1 AND 4),
 order_id uuid REFERENCES ad_orders(id),PRIMARY KEY(hour,slot)
);
CREATE TABLE ad_profile_cycles (
 profile_id uuid PRIMARY KEY REFERENCES profiles(id) ON DELETE CASCADE,
 cycle_id uuid NOT NULL DEFAULT gen_random_uuid(), baseline double precision NOT NULL DEFAULT 0,
 interval_seconds integer NOT NULL, policy_version integer NOT NULL,
 slot_hour timestamptz, slot_number integer,
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE ad_delivery_opportunities (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), cycle_id uuid NOT NULL,
 profile_id uuid NOT NULL, customer_ref text NOT NULL, playback_id uuid NOT NULL,
 order_id uuid NOT NULL REFERENCES ad_orders(id),campaign_id uuid NOT NULL REFERENCES ad_campaigns(id),
 state text NOT NULL CHECK(state IN ('RESERVED','AUTHORIZED','CONFIRMED','FAILED','UNCERTAIN','RELEASED','EXTRA')),
 created_at timestamptz NOT NULL DEFAULT now(),expires_at timestamptz NOT NULL,
 authorized_at timestamptz, confirmed_at timestamptz, finished_at timestamptz,
 display_seconds integer NOT NULL CHECK(display_seconds BETWEEN 3 AND 30),
 asset_url text NOT NULL, alt_text text NOT NULL, height_fraction double precision NOT NULL,
 rule_version integer NOT NULL DEFAULT 1,
 CHECK(confirmed_at IS NULL OR authorized_at IS NOT NULL)
);
CREATE UNIQUE INDEX ad_active_cycle_idx ON ad_delivery_opportunities(cycle_id) WHERE state IN ('RESERVED','AUTHORIZED','UNCERTAIN','CONFIRMED');
CREATE INDEX ad_opportunity_order_idx ON ad_delivery_opportunities(order_id,state);
CREATE INDEX ad_opportunity_profile_idx ON ad_delivery_opportunities(profile_id,created_at);
CREATE TABLE ad_order_reach (
 order_id uuid NOT NULL REFERENCES ad_orders(id),profile_id uuid NOT NULL,opportunity_id uuid NOT NULL REFERENCES ad_delivery_opportunities(id),
 confirmed boolean NOT NULL DEFAULT false,PRIMARY KEY(order_id,profile_id)
);
CREATE TABLE ad_commercial_audit (
 id bigserial PRIMARY KEY, actor_id text NOT NULL, action text NOT NULL, subject_id text NOT NULL,
 details jsonb NOT NULL,created_at timestamptz NOT NULL DEFAULT now()
);
-- +goose Down
DROP TABLE ad_commercial_audit,ad_order_reach,ad_delivery_opportunities,ad_profile_cycles,ad_inventory_slots,ad_inventory_hours,ad_orders,ad_delivery_policy;
