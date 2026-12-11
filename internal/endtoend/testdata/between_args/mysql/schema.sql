CREATE TABLE products (
    id          BIGINT  NOT NULL AUTO_INCREMENT,
    name        TEXT    NOT NULL,
    price       INT     NOT NULL,
    PRIMARY KEY (id)
);

CREATE TABLE discounts (
    product_id  BIGINT  NOT NULL,
    price       BIGINT
);
