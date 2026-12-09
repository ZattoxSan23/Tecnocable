-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS unaccent WITH SCHEMA public;

-- Immutable wrapper makes the exact normalization used by the query indexable.
CREATE FUNCTION admin_search_norm(text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
 SELECT lower(public.unaccent('public.unaccent'::regdictionary,regexp_replace(btrim($1),'[[:space:]]+',' ','g')))
$$;

CREATE INDEX movies_admin_search_title_idx ON movies USING gin (admin_search_norm(title) gin_trgm_ops) WHERE archived_at IS NULL;
CREATE INDEX movies_admin_search_original_idx ON movies USING gin (admin_search_norm(original_title) gin_trgm_ops) WHERE archived_at IS NULL;
CREATE INDEX series_admin_search_title_idx ON series USING gin (admin_search_norm(title) gin_trgm_ops) WHERE archived_at IS NULL;
CREATE INDEX series_admin_search_original_idx ON series USING gin (admin_search_norm(original_title) gin_trgm_ops) WHERE archived_at IS NULL;
CREATE INDEX channels_admin_search_name_idx ON channels USING gin (admin_search_norm(name) gin_trgm_ops) WHERE archived_at IS NULL;
CREATE INDEX episodes_admin_search_title_idx ON episodes USING gin (admin_search_norm(title) gin_trgm_ops) WHERE archived_at IS NULL;
CREATE INDEX categories_admin_search_name_idx ON categories USING gin (admin_search_norm(name) gin_trgm_ops) WHERE archived_at IS NULL;
CREATE INDEX ad_campaigns_admin_search_name_idx ON ad_campaigns USING gin (admin_search_norm(name) gin_trgm_ops) WHERE archived_at IS NULL;
CREATE INDEX ad_orders_campaign_search_idx ON ad_orders (campaign_id);
CREATE INDEX ad_orders_admin_search_name_idx ON ad_orders USING gin (admin_search_norm(name) gin_trgm_ops);
CREATE INDEX ad_orders_admin_search_advertiser_idx ON ad_orders USING gin (admin_search_norm(advertiser) gin_trgm_ops);
CREATE INDEX admin_users_admin_search_username_idx ON admin_users USING gin (admin_search_norm(username) gin_trgm_ops);
CREATE INDEX profile_templates_admin_search_name_idx ON profile_templates USING gin (admin_search_norm(name) gin_trgm_ops);
CREATE INDEX movies_admin_search_order_idx ON movies (admin_search_norm(title),id) WHERE archived_at IS NULL;
CREATE INDEX series_admin_search_order_idx ON series (admin_search_norm(title),id) WHERE archived_at IS NULL;
CREATE INDEX channels_admin_search_order_idx ON channels (admin_search_norm(name),id) WHERE archived_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS channels_admin_search_order_idx;
DROP INDEX IF EXISTS series_admin_search_order_idx;
DROP INDEX IF EXISTS movies_admin_search_order_idx;
DROP INDEX IF EXISTS profile_templates_admin_search_name_idx;
DROP INDEX IF EXISTS admin_users_admin_search_username_idx;
DROP INDEX IF EXISTS ad_orders_admin_search_advertiser_idx;
DROP INDEX IF EXISTS ad_orders_admin_search_name_idx;
DROP INDEX IF EXISTS ad_orders_campaign_search_idx;
DROP INDEX IF EXISTS ad_campaigns_admin_search_name_idx;
DROP INDEX IF EXISTS categories_admin_search_name_idx;
DROP INDEX IF EXISTS episodes_admin_search_title_idx;
DROP INDEX IF EXISTS channels_admin_search_name_idx;
DROP INDEX IF EXISTS series_admin_search_original_idx;
DROP INDEX IF EXISTS series_admin_search_title_idx;
DROP INDEX IF EXISTS movies_admin_search_original_idx;
DROP INDEX IF EXISTS movies_admin_search_title_idx;
DROP FUNCTION IF EXISTS admin_search_norm(text);
