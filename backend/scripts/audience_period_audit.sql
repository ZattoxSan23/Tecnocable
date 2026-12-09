-- Read-only comparison for «Últimas 24 horas completas» and «Hoy en Perú».
WITH bounds AS (
  SELECT now() AS sampled_at,
         date_trunc('hour',now())-interval '24 hours' AS last24_from,
         date_trunc('hour',now()) AS last24_to,
         date_trunc('day',now() AT TIME ZONE 'America/Lima') AT TIME ZONE 'America/Lima' AS today_from
), section_rows AS (
  SELECT hour,section,navigation_seconds,visits FROM audience_section_hourly
  UNION ALL
  SELECT hour,section,navigation_seconds,visits FROM audience_section_archive
), content_rows AS (
  SELECT hour,content_type,watched_seconds,starts FROM audience_content_hourly
  UNION ALL
  SELECT hour,content_type,watched_seconds,starts FROM audience_content_archive
)
SELECT 'secciones' AS dataset,'ultimas_24h_completas' AS period,
       b.last24_from AS from_at,b.last24_to AS to_at,count(DISTINCT s.hour) AS hour_buckets,
       coalesce(sum(s.navigation_seconds),0) AS seconds,
       coalesce(sum(s.visits),0) AS events
FROM bounds b LEFT JOIN section_rows s ON s.hour>=b.last24_from AND s.hour<b.last24_to
GROUP BY b.last24_from,b.last24_to
UNION ALL
SELECT 'secciones','hoy_peru',b.today_from,b.sampled_at,count(DISTINCT s.hour),
       coalesce(sum(s.navigation_seconds),0),coalesce(sum(s.visits),0)
FROM bounds b LEFT JOIN section_rows s ON s.hour>=b.today_from AND s.hour<b.sampled_at
GROUP BY b.today_from,b.sampled_at
UNION ALL
SELECT 'contenidos','ultimas_24h_completas',b.last24_from,b.last24_to,count(DISTINCT c.hour),
       coalesce(sum(c.watched_seconds),0),coalesce(sum(c.starts),0)
FROM bounds b LEFT JOIN content_rows c ON c.hour>=b.last24_from AND c.hour<b.last24_to
GROUP BY b.last24_from,b.last24_to
UNION ALL
SELECT 'contenidos','hoy_peru',b.today_from,b.sampled_at,count(DISTINCT c.hour),
       coalesce(sum(c.watched_seconds),0),coalesce(sum(c.starts),0)
FROM bounds b LEFT JOIN content_rows c ON c.hour>=b.today_from AND c.hour<b.sampled_at
GROUP BY b.today_from,b.sampled_at
ORDER BY dataset,period;
