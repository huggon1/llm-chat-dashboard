-- +goose Up
CREATE TABLE conversations (
    id            BIGSERIAL PRIMARY KEY,
    platform_id   INT NOT NULL REFERENCES platforms(id),
    external_id   VARCHAR(255) NOT NULL,
    title         TEXT NOT NULL DEFAULT 'New chat',
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL,
    message_count INT NOT NULL DEFAULT 0,
    model_slug    VARCHAR(100),
    UNIQUE(platform_id, external_id)
);

-- +goose Down
DROP TABLE IF EXISTS conversations;
