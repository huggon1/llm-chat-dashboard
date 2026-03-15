-- +goose Up
CREATE TABLE analysis_reports (
    id                  BIGSERIAL PRIMARY KEY,
    title               TEXT NOT NULL,
    period_type         VARCHAR(20) NOT NULL,
    from_date           TIMESTAMPTZ NOT NULL,
    to_date             TIMESTAMPTZ NOT NULL,
    platform_scope      VARCHAR(50) NOT NULL DEFAULT 'all',
    summary             TEXT NOT NULL,
    blockers            TEXT NOT NULL,
    recommendations     TEXT NOT NULL,
    prompt_templates    TEXT NOT NULL,
    background_presets  TEXT NOT NULL,
    markdown            TEXT NOT NULL,
    version             INT NOT NULL DEFAULT 1,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_analysis_reports_period ON analysis_reports (period_type, from_date, to_date);

-- +goose Down
DROP TABLE IF EXISTS analysis_reports;
