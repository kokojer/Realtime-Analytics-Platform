BEGIN;

DROP TABLE IF EXISTS api_keys;

DROP FUNCTION IF EXISTS soft_delete_api_key();

COMMIT;
