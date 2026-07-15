-- name: CountAPIKeys :one
SELECT count(*)
FROM api_keys
WHERE deleted_at IS NULL;

-- name: ListAPIKeys :many
SELECT id::text, name, key_prefix AS prefix, created_at
FROM api_keys
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CreateAPIKey :one
INSERT INTO api_keys (name, key_prefix, key_hash)
VALUES ($1, $2, $3)
RETURNING id::text, name, key_prefix AS prefix, created_at;

-- name: DeleteAPIKey :execrows
UPDATE api_keys
SET deleted_at = now()
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetActiveAPIKeyByHash :one
SELECT id::text, name, key_prefix AS prefix, created_at
FROM api_keys
WHERE key_hash = $1
  AND deleted_at IS NULL;
