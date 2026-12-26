CREATE TABLE events (
    tenant_id UUID,
    month UInt32,
    id UInt64,
    name String
) ENGINE = MergeTree PARTITION BY tenant_id ORDER BY id;

CREATE TABLE visits (
    tenant_id UUID,
    month UInt32,
    hits UInt64
) ENGINE = MergeTree PARTITION BY (tenant_id, month) ORDER BY month;
