-- +goose Up
-- Preserve policies edited by an administrator; upgrade only the original seed.
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS (SELECT 1 FROM rating_policy_versions WHERE version='2026-09-27-db-v1' AND active) THEN
  UPDATE rating_policy_versions SET active=false WHERE version='2026-09-27-db-v1';
  INSERT INTO rating_policy_versions(version,reason,created_by,active)
  VALUES ('2026-09-27-db-v2','Automatic conservative foreign TMDB age fallback when Peru has no certification','SYSTEM',true)
  ON CONFLICT (version) DO UPDATE SET active=true;
  INSERT INTO rating_policy_rules(version,provider,country,system,media_type,raw_rating,level)
  SELECT '2026-09-27-db-v2',provider,country,system,media_type,raw_rating,level
  FROM rating_policy_rules WHERE version='2026-09-27-db-v1'
  ON CONFLICT (version,provider,country,system,media_type,raw_rating) DO NOTHING;

  INSERT INTO rating_policy_rules(version,provider,country,system,media_type,raw_rating,level)
  SELECT '2026-09-27-db-v2','TMDB',labels.country,media.system,media.kind,labels.raw_rating,labels.level
  FROM (VALUES
   ('MX','AA','ATP'),('MX','A','ATP'),('MX','B','13+'),('MX','B12','13+'),('MX','B15','16+'),('MX','C','18+'),('MX','D','18+'),
   ('AR','ATP','ATP'),('AR','APT','ATP'),('AR','TP','ATP'),('AR','7','7+'),('AR','7+','7+'),
   ('ES','A','ATP'),('ES','7','7+'),('ES','7+','7+'),
   ('GB','U','ATP'),('GB','PG','13+'),('GB','12A','13+')
  ) AS labels(country,raw_rating,level)
  CROSS JOIN (VALUES ('movie','TMDB_RELEASE_DATES'),('series','TMDB_CONTENT_RATINGS')) AS media(kind,system)
  ON CONFLICT (version,provider,country,system,media_type,raw_rating) DO UPDATE SET level=EXCLUDED.level;

  INSERT INTO rating_policy_rules(version,provider,country,system,media_type,raw_rating,level) VALUES
   ('2026-09-27-db-v2','TMDB','US','TMDB_RELEASE_DATES','movie','G','ATP'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_RELEASE_DATES','movie','PG','13+'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_RELEASE_DATES','movie','PG-13','13+'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_RELEASE_DATES','movie','R','18+'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_RELEASE_DATES','movie','NC-17','18+'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_CONTENT_RATINGS','series','TV-Y','ATP'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_CONTENT_RATINGS','series','TV-Y7','7+'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_CONTENT_RATINGS','series','TV-G','ATP'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_CONTENT_RATINGS','series','TV-PG','13+'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_CONTENT_RATINGS','series','TV-14','16+'),
   ('2026-09-27-db-v2','TMDB','US','TMDB_CONTENT_RATINGS','series','TV-MA','18+');
 END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS (SELECT 1 FROM rating_policy_versions WHERE version='2026-09-27-db-v2' AND active) THEN
  UPDATE rating_policy_versions SET active=false WHERE version='2026-09-27-db-v2';
  UPDATE rating_policy_versions SET active=true WHERE version='2026-09-27-db-v1';
 END IF;
END $$;
-- +goose StatementEnd
