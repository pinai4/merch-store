-- +goose Up
-- The column does not exist, so this migration fails.
CREATE INDEX products_price_idx ON products (price_cents);
