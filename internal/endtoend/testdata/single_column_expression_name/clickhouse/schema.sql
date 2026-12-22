CREATE TABLE events (
    day Date,
    value UInt64
) ENGINE = MergeTree ORDER BY day;
