-- +goose Up
ALTER TABLE analysis_reports
    ADD COLUMN filters_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN metrics_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN comparison_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN evidence_json JSONB NOT NULL DEFAULT '[]'::jsonb;

-- +goose Down
ALTER TABLE analysis_reports
    DROP COLUMN IF EXISTS evidence_json,
    DROP COLUMN IF EXISTS comparison_json,
    DROP COLUMN IF EXISTS metrics_json,
    DROP COLUMN IF EXISTS filters_json;
