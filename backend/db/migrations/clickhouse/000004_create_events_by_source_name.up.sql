CREATE TABLE events_by_source_name
(
    event_source LowCardinality(String),
    event_name LowCardinality(String),
    first_seen SimpleAggregateFunction(min, DateTime64(3, 'UTC')),
    last_seen SimpleAggregateFunction(max, DateTime64(3, 'UTC'))
)
ENGINE = AggregatingMergeTree
ORDER BY (event_source, event_name)
TTL toDateTime(last_seen) + INTERVAL 180 DAY;
