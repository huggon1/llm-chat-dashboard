-- +goose Up
CREATE TABLE messages (
    id              BIGSERIAL PRIMARY KEY,
    conversation_id BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    external_id     VARCHAR(255),
    role            VARCHAR(20) NOT NULL,
    content         TEXT NOT NULL DEFAULT '',
    model_slug      VARCHAR(100),
    created_at      TIMESTAMPTZ,
    sort_order      INT NOT NULL DEFAULT 0,
    token_estimate  INT,
    UNIQUE(conversation_id, external_id)
);

-- +goose Down
DROP TABLE IF EXISTS messages;
