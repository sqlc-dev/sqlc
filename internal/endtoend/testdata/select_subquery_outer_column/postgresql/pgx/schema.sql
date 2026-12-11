CREATE TABLE depots (
    id BIGSERIAL PRIMARY KEY,
    name text NOT NULL
);

CREATE TABLE trucks (
    id BIGSERIAL PRIMARY KEY,
    depot_id bigint NOT NULL,
    plate text NOT NULL
);
