CREATE MATERIALIZED VIEW events_by_source_name_mv
TO events_by_source_name
AS
SELECT
    event_source,
    event_name,
    min(event_time) AS first_seen,
    max(event_time) AS last_seen
FROM events_raw
GROUP BY
    event_source,
    event_name;
