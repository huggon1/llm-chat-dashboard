-- +goose Up
CREATE TABLE raw_capture_events (
    id                  BIGSERIAL PRIMARY KEY,
    platform            VARCHAR(50) NOT NULL,
    source              VARCHAR(50) NOT NULL,
    conversation_id     VARCHAR(255) NOT NULL,
    title               TEXT NOT NULL DEFAULT '',
    page_url            TEXT NOT NULL DEFAULT '',
    captured_at         TIMESTAMPTZ NOT NULL,
    payload             JSONB NOT NULL,
    processed_at        TIMESTAMPTZ,
    processing_error    TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_raw_capture_events_platform ON raw_capture_events (platform, source);
CREATE INDEX idx_raw_capture_events_conversation ON raw_capture_events (conversation_id, captured_at DESC);

-- +goose Down
DROP TABLE IF EXISTS raw_capture_events;
