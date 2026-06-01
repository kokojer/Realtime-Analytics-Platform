CREATE TABLE events_raw
(
    id UUID DEFAULT generateUUIDv4(),
    event_time DateTime64(3, 'UTC'),
    received_at DateTime64(3, 'UTC') DEFAULT now64(3),
    event_name LowCardinality(String),
    event_source LowCardinality(String),
    event_type LowCardinality(String),
    payload String,
    api_key_id UUID
)
ENGINE = MergeTree
PARTITION BY toYYYYMMDD(event_time)
ORDER BY (event_time, event_source, event_name, event_type, api_key_id, id)
TTL toDateTime(event_time) + INTERVAL 180 DAY;
