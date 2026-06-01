CREATE TABLE events_by_minute
(
    minute DateTime('UTC'),
    event_source LowCardinality(String),
    event_name LowCardinality(String),
    event_type LowCardinality(String),
    events_count UInt64
)
ENGINE = SummingMergeTree
PARTITION BY toYYYYMMDD(minute)
ORDER BY (minute, event_source, event_name, event_type)
TTL minute + INTERVAL 180 DAY;
