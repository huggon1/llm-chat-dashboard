-- +goose Up
CREATE TABLE platforms (
    id           SERIAL PRIMARY KEY,
    name         VARCHAR(50) NOT NULL UNIQUE,
    display_name VARCHAR(100) NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO platforms (name, display_name) VALUES ('chatgpt', 'ChatGPT');

-- +goose Down
DROP TABLE IF EXISTS platforms;
