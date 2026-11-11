-- +goose Up
-- Existing decisions remain untouched. New reviews retain the source label,
-- mapping version, reference, reviewer and verification time as one record.
ALTER TABLE movies ADD COLUMN rating_review JSONB;
ALTER TABLE series ADD COLUMN rating_review JSONB;

-- +goose Down
ALTER TABLE series DROP COLUMN rating_review;
ALTER TABLE movies DROP COLUMN rating_review;
