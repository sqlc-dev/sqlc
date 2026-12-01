CREATE TABLE players (
    id BIGINT NOT NULL,
    name VARCHAR NOT NULL
);

CREATE TABLE statuses (
    player_id BIGINT NOT NULL,
    status VARCHAR NOT NULL
);
