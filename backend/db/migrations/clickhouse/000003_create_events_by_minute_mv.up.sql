CREATE MATERIALIZED VIEW events_by_minute_mv
TO events_by_minute
AS
SELECT
    toStartOfMinute(event_time) AS minute,
    event_source,
    event_name,
    event_type,
    count() AS events_count
FROM events_raw
GROUP BY
    minute,
    event_source,
    event_name,
    event_type;
