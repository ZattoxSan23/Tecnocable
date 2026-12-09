-- Apply only after reviewing ad_schedule_audit.sql. Supply -v target=<order UUID>.
-- The advisory lock is shared with commercial writes in the API.
BEGIN;
SELECT pg_advisory_xact_lock(620326);
WITH released AS (
  UPDATE ad_inventory_slots s SET order_id=NULL
  FROM ad_orders o
  WHERE o.id=:'target'::uuid AND s.order_id=o.id AND o.mode='SHARE'
    AND o.withdrawn_at IS NULL AND o.allowed_hours IS NOT NULL
    AND NOT(s.hour=ANY(o.allowed_hours))
  RETURNING s.hour,s.slot
), grouped AS (
  SELECT hour,count(*) AS parts FROM released GROUP BY hour
), impact AS (
  SELECT count(*) AS hours,coalesce(sum(parts),0) AS parts,
    coalesce(jsonb_agg(jsonb_build_object('hour',hour,'parts',parts) ORDER BY hour),'[]'::jsonb) AS removed_hours
  FROM grouped
)
INSERT INTO ad_commercial_audit(actor_id,action,subject_id,details)
SELECT 'system:ad_schedule_reconcile','ORDER_SCHEDULE_RECONCILE',:'target',
       jsonb_build_object('reason','operational slots outside final schedule','hours',hours,'parts',parts,'removed_hours',removed_hours,'effective_at',clock_timestamp())
FROM impact WHERE parts>0;
SELECT count(*) AS remaining_stale_parts
FROM ad_inventory_slots s JOIN ad_orders o ON o.id=s.order_id
WHERE o.id=:'target'::uuid AND NOT(s.hour=ANY(o.allowed_hours));
COMMIT;
