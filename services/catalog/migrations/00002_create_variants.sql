-- +goose Up
CREATE TABLE variants (
    sku         text   PRIMARY KEY,
    product_id  uuid   NOT NULL REFERENCES products (id),
    -- Attribute name to value, both strings: {"size": "M", "colour": "black"}.
    attributes  jsonb  NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(attributes) = 'object'),
    -- US cents (docs/architecture/README.md §6).
    price_cents bigint NOT NULL CHECK (price_cents >= 0)
);

CREATE INDEX variants_product_id_idx ON variants (product_id);
