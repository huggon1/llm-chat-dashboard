-- +goose Up
ALTER TABLE messages
    ADD COLUMN IF NOT EXISTS content_hash VARCHAR(64),
    ADD COLUMN IF NOT EXISTS dedupe_key VARCHAR(255);

UPDATE messages
SET content_hash = COALESCE(content_hash, md5(content)),
    dedupe_key = COALESCE(
        dedupe_key,
        CASE
            WHEN external_id IS NOT NULL AND external_id <> '' THEN 'ext:' || external_id
            ELSE 'legacy:' || id::text
        END
    );

ALTER TABLE messages
    ALTER COLUMN content_hash SET NOT NULL,
    ALTER COLUMN dedupe_key SET NOT NULL;

ALTER TABLE messages
    ALTER COLUMN content_hash SET DEFAULT '',
    ALTER COLUMN dedupe_key SET DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_messages_conversation_dedupe_key
    ON messages(conversation_id, dedupe_key);

CREATE INDEX IF NOT EXISTS idx_messages_content_hash
    ON messages(content_hash);

-- +goose Down
DROP INDEX IF EXISTS idx_messages_content_hash;
DROP INDEX IF EXISTS idx_messages_conversation_dedupe_key;

ALTER TABLE messages
    DROP COLUMN IF EXISTS dedupe_key,
    DROP COLUMN IF EXISTS content_hash;
