-- Read-only report of operational ad parts outside a sale's current contract.
-- Run with psql -f backend/scripts/ad_schedule_audit.sql.
SELECT o.id,
       o.name,
       o.advertiser,
       o.status,
       s.hour AT TIME ZONE 'America/Lima' AS hour_peru,
       count(*) AS stale_parts,
       CASE WHEN s.hour + interval '1 hour' <= now() THEN 'elapsed'
            WHEN s.hour <= now() THEN 'current' ELSE 'future' END AS timing,
       (SELECT count(*) FROM ad_delivery_opportunities p
         WHERE p.order_id=o.id AND date_trunc('hour',p.created_at)=s.hour
           AND p.state='RESERVED') AS unstarted_opportunities
FROM ad_orders o
JOIN ad_inventory_slots s ON s.order_id=o.id
WHERE o.mode='SHARE' AND o.withdrawn_at IS NULL
  AND o.allowed_hours IS NOT NULL
  AND NOT(s.hour=ANY(o.allowed_hours))
GROUP BY o.id,s.hour
ORDER BY o.name,s.hour;

SELECT o.id, o.name,
       h.hour AT TIME ZONE 'America/Lima' AS hour_peru,
       count(s.slot) AS assigned_parts
FROM ad_orders o
CROSS JOIN LATERAL unnest(o.allowed_hours) AS h(hour)
LEFT JOIN ad_inventory_slots s ON s.hour=h.hour AND s.order_id=o.id
WHERE o.mode='SHARE' AND o.status='ACTIVE' AND o.withdrawn_at IS NULL
  AND h.hour + interval '1 hour' > now()
GROUP BY o.id,h.hour
HAVING count(s.slot)=0
ORDER BY o.name,h.hour;
