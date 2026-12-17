CREATE TABLE IF NOT EXISTS TokenMetering (
    team_id String,
    user_id String,
    plan_credits Float64,
    request_id UUID
) ENGINE = MergeTree ORDER BY request_id;

ALTER TABLE TokenMetering ADD COLUMN IF NOT EXISTS model String;
