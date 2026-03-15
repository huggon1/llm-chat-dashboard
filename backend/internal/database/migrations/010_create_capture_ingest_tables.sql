-- +goose Up
CREATE TABLE capture_sessions (
    id               BIGSERIAL PRIMARY KEY,
    agent_id         VARCHAR(255) NOT NULL,
    session_key      VARCHAR(255) NOT NULL,
    platform         VARCHAR(50) NOT NULL,
    browser_name     VARCHAR(100),
    browser_version  TEXT,
    target_id        VARCHAR(255),
    page_url         TEXT NOT NULL,
    conversation_key VARCHAR(255) NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at     TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX idx_capture_sessions_agent_session
    ON capture_sessions(agent_id, session_key);

CREATE INDEX idx_capture_sessions_last_seen_at
    ON capture_sessions(last_seen_at DESC);

CREATE TABLE capture_events (
    id                 BIGSERIAL PRIMARY KEY,
    capture_session_id BIGINT NOT NULL REFERENCES capture_sessions(id) ON DELETE CASCADE,
    platform           VARCHAR(50) NOT NULL,
    capture_method     VARCHAR(100) NOT NULL,
    conversation_key   VARCHAR(255) NOT NULL,
    page_url           TEXT NOT NULL,
    schema_version     VARCHAR(32) NOT NULL,
    title              TEXT,
    raw_payload        JSONB NOT NULL DEFAULT '{}'::jsonb,
    dom_snapshot_json  JSONB,
    content_hash       VARCHAR(128) NOT NULL,
    parse_status       VARCHAR(32) NOT NULL DEFAULT 'pending',
    parse_attempts     INT NOT NULL DEFAULT 0,
    parse_error        TEXT,
    captured_at        TIMESTAMPTZ NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    normalized_at      TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_capture_events_session_hash
    ON capture_events(capture_session_id, content_hash);

CREATE INDEX idx_capture_events_status_created
    ON capture_events(parse_status, created_at DESC);

CREATE INDEX idx_capture_events_platform_captured
    ON capture_events(platform, captured_at DESC);

-- +goose Down
DROP TABLE IF EXISTS capture_events;
DROP INDEX IF EXISTS idx_capture_sessions_last_seen_at;
DROP INDEX IF EXISTS idx_capture_sessions_agent_session;
DROP TABLE IF EXISTS capture_sessions;
