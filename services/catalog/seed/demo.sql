-- Demo products for local development, loaded with `task catalog:seed`.
--
-- The ids and SKUs are fixed and existing rows are skipped, so the file can be
-- run again. A changed row is not updated in a database that already has it.

INSERT INTO products (id, title, description, created_at) VALUES
    ('01980a5c-1c00-7000-8000-000000000001', 'Gopher T-shirt', 'Soft cotton T-shirt with a gopher print.',        '2026-01-01 10:00:00+00'),
    ('01980a5c-1c00-7000-8000-000000000002', 'Gopher Mug',     'Ceramic mug, 330 ml. Dishwasher safe.',           '2026-01-01 10:01:00+00'),
    ('01980a5c-1c00-7000-8000-000000000003', 'Gopher Pen',     'Ballpoint pen with a metal body and a soft grip.', '2026-01-01 10:02:00+00')
ON CONFLICT DO NOTHING;

INSERT INTO variants (sku, product_id, attributes, price_cents) VALUES
    ('TSHIRT-BLACK-S', '01980a5c-1c00-7000-8000-000000000001', '{"size": "S", "colour": "black"}', 2500),
    ('TSHIRT-BLACK-M', '01980a5c-1c00-7000-8000-000000000001', '{"size": "M", "colour": "black"}', 2500),
    ('TSHIRT-BLACK-L', '01980a5c-1c00-7000-8000-000000000001', '{"size": "L", "colour": "black"}', 2500),
    ('TSHIRT-WHITE-S', '01980a5c-1c00-7000-8000-000000000001', '{"size": "S", "colour": "white"}', 2500),
    ('TSHIRT-WHITE-M', '01980a5c-1c00-7000-8000-000000000001', '{"size": "M", "colour": "white"}', 2500),
    ('TSHIRT-WHITE-L', '01980a5c-1c00-7000-8000-000000000001', '{"size": "L", "colour": "white"}', 2500),
    ('MUG-WHITE',      '01980a5c-1c00-7000-8000-000000000002', '{"colour": "white"}',              1450),
    ('MUG-BLACK',      '01980a5c-1c00-7000-8000-000000000002', '{"colour": "black"}',              1600),
    ('PEN-BLUE',       '01980a5c-1c00-7000-8000-000000000003', '{"colour": "blue"}',                350),
    ('PEN-BLACK',      '01980a5c-1c00-7000-8000-000000000003', '{"colour": "black"}',               350)
ON CONFLICT DO NOTHING;
