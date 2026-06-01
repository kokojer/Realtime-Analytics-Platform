BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE FUNCTION soft_delete_api_key()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE api_keys
    SET deleted_at = now()
    WHERE id = OLD.id
      AND deleted_at IS NULL;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    key_prefix VARCHAR(255) NOT NULL,
    key_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT api_keys_name_not_empty CHECK (length(trim(name)) > 0),
    CONSTRAINT api_keys_key_prefix_not_empty CHECK (length(trim(key_prefix)) > 0),
    CONSTRAINT api_keys_key_hash_not_empty CHECK (length(trim(key_hash)) > 0)
);

CREATE UNIQUE INDEX api_keys_key_hash_unique_idx ON api_keys (key_hash);
CREATE UNIQUE INDEX api_keys_key_prefix_unique_idx ON api_keys (key_prefix);
CREATE INDEX api_keys_created_at_idx ON api_keys (created_at DESC);
CREATE INDEX api_keys_not_deleted_hash_idx
    ON api_keys (key_hash)
    WHERE deleted_at IS NULL;

CREATE TRIGGER api_keys_soft_delete
BEFORE DELETE ON api_keys
FOR EACH ROW
EXECUTE FUNCTION soft_delete_api_key();

COMMIT;
