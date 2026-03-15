-- +goose Up
INSERT INTO platforms (name, display_name)
VALUES
    ('claude', 'Claude'),
    ('gemini', 'Gemini')
ON CONFLICT (name) DO NOTHING;

-- +goose Down
DELETE FROM platforms
WHERE name IN ('claude', 'gemini');
