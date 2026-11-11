-- +goose Up
CREATE TABLE ad_business_settings (
 id boolean PRIMARY KEY DEFAULT true CHECK(id),
 version integer NOT NULL DEFAULT 1,
 dayparts jsonb NOT NULL,
 suggested_packages jsonb NOT NULL DEFAULT '[]'::jsonb,
 updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO ad_business_settings(id,dayparts) VALUES(true,'[{"id":"morning","name":"Mañana","start_hour":6,"end_hour":12},{"id":"afternoon","name":"Tarde","start_hour":12,"end_hour":18},{"id":"night","name":"Noche","start_hour":18,"end_hour":6}]');
-- +goose Down
DROP TABLE ad_business_settings;
