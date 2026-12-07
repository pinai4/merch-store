-- +goose Up
CREATE TABLE variants (
    sku         text PRIMARY KEY,
    product_id  bigint NOT NULL REFERENCES products (id),
    price_cents bigint NOT NULL
);
