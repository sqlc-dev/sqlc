CREATE TABLE accounts (
    id      bigserial PRIMARY KEY,
    owner   text      NOT NULL,
    balance bigint    NOT NULL
);

CREATE TABLE ledger (
    id         bigserial PRIMARY KEY,
    account_id bigint    NOT NULL,
    amount     bigint    NOT NULL,
    note       text
);

CREATE TABLE ledger_archive (
    id   bigint PRIMARY KEY,
    note text
);
