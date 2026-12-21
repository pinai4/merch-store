-- Demo products for local development, loaded with `task catalog:seed`.
--
-- The ids and SKUs are fixed and existing rows are skipped, so the file can be
-- run again. A changed row is not updated in a database that already has it.
--
-- There are more products than fit on one page of the marketplace home page
-- (12), so its link to the next page is shown.

INSERT INTO products (id, title, description, created_at) VALUES
    ('01980a5c-1c00-7000-8000-000000000001', 'Gopher T-shirt',      'Soft cotton T-shirt with a gopher print.',                       '2026-01-01 10:00:00+00'),
    ('01980a5c-1c00-7000-8000-000000000002', 'Gopher Mug',          'Ceramic mug, 330 ml. Dishwasher safe.',                          '2026-01-01 10:01:00+00'),
    ('01980a5c-1c00-7000-8000-000000000003', 'Gopher Pen',          'Ballpoint pen with a metal body and a soft grip.',               '2026-01-01 10:02:00+00'),
    ('01980a5c-1c00-7000-8000-000000000004', 'Gopher Hoodie',       'Warm fleece hoodie with a front pocket.',                        '2026-01-01 10:03:00+00'),
    ('01980a5c-1c00-7000-8000-000000000005', 'Gopher Cap',          'Cotton cap with an embroidered gopher and an adjustable strap.', '2026-01-01 10:04:00+00'),
    ('01980a5c-1c00-7000-8000-000000000006', 'Gopher Beanie',       'Knitted beanie, one size.',                                      '2026-01-01 10:05:00+00'),
    ('01980a5c-1c00-7000-8000-000000000007', 'Gopher Socks',        'Pair of cotton socks with a gopher pattern.',                    '2026-01-01 10:06:00+00'),
    ('01980a5c-1c00-7000-8000-000000000008', 'Gopher Tote Bag',     'Canvas tote bag with long handles.',                             '2026-01-01 10:07:00+00'),
    ('01980a5c-1c00-7000-8000-000000000009', 'Gopher Backpack',     'Backpack with a padded laptop sleeve, 20 l.',                    '2026-01-01 10:08:00+00'),
    ('01980a5c-1c00-7000-8000-000000000010', 'Gopher Notebook',     'Dotted notebook, 160 pages.',                                    '2026-01-01 10:09:00+00'),
    ('01980a5c-1c00-7000-8000-000000000011', 'Gopher Sticker Pack', 'Ten vinyl stickers. Weatherproof.',                              '2026-01-01 10:10:00+00'),
    ('01980a5c-1c00-7000-8000-000000000012', 'Gopher Water Bottle', 'Insulated steel bottle, 500 ml.',                                '2026-01-01 10:11:00+00'),
    ('01980a5c-1c00-7000-8000-000000000013', 'Gopher Mouse Pad',    'Mouse pad with a non-slip rubber base.',                         '2026-01-01 10:12:00+00'),
    ('01980a5c-1c00-7000-8000-000000000014', 'Gopher Keychain',     'Metal keychain in the shape of a gopher.',                       '2026-01-01 10:13:00+00'),
    ('01980a5c-1c00-7000-8000-000000000015', 'Gopher Plush Toy',    'Soft plush gopher, 20 cm tall.',                                 '2026-01-01 10:14:00+00')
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
    ('PEN-BLACK',      '01980a5c-1c00-7000-8000-000000000003', '{"colour": "black"}',               350),
    ('HOODIE-GREY-S',  '01980a5c-1c00-7000-8000-000000000004', '{"size": "S", "colour": "grey"}',  5500),
    ('HOODIE-GREY-M',  '01980a5c-1c00-7000-8000-000000000004', '{"size": "M", "colour": "grey"}',  5500),
    ('HOODIE-GREY-L',  '01980a5c-1c00-7000-8000-000000000004', '{"size": "L", "colour": "grey"}',  5500),
    ('HOODIE-GREY-XL', '01980a5c-1c00-7000-8000-000000000004', '{"size": "XL", "colour": "grey"}', 5800),
    ('CAP-BLACK',      '01980a5c-1c00-7000-8000-000000000005', '{"colour": "black"}',              1900),
    ('CAP-BLUE',       '01980a5c-1c00-7000-8000-000000000005', '{"colour": "blue"}',               1900),
    ('BEANIE-GREY',    '01980a5c-1c00-7000-8000-000000000006', '{"colour": "grey"}',               1700),
    ('SOCKS-S-M',      '01980a5c-1c00-7000-8000-000000000007', '{"size": "S-M"}',                   900),
    ('SOCKS-L-XL',     '01980a5c-1c00-7000-8000-000000000007', '{"size": "L-XL"}',                  900),
    ('TOTE-NATURAL',   '01980a5c-1c00-7000-8000-000000000008', '{"colour": "natural"}',            1250),
    ('TOTE-BLACK',     '01980a5c-1c00-7000-8000-000000000008', '{"colour": "black"}',              1350),
    ('BACKPACK-BLACK', '01980a5c-1c00-7000-8000-000000000009', '{"colour": "black"}',              6900),
    ('NOTEBOOK-A5',    '01980a5c-1c00-7000-8000-000000000010', '{"size": "A5"}',                   1100),
    ('NOTEBOOK-A6',    '01980a5c-1c00-7000-8000-000000000010', '{"size": "A6"}',                    800),
    ('STICKERS-10',    '01980a5c-1c00-7000-8000-000000000011', '{}',                                500),
    ('BOTTLE-WHITE',   '01980a5c-1c00-7000-8000-000000000012', '{"colour": "white"}',              2400),
    ('BOTTLE-BLUE',    '01980a5c-1c00-7000-8000-000000000012', '{"colour": "blue"}',               2400),
    ('MOUSEPAD-M',     '01980a5c-1c00-7000-8000-000000000013', '{"size": "M"}',                    1200),
    ('MOUSEPAD-XL',    '01980a5c-1c00-7000-8000-000000000013', '{"size": "XL"}',                   2200),
    ('KEYCHAIN-METAL', '01980a5c-1c00-7000-8000-000000000014', '{}',                                650),
    ('PLUSH-BLUE',     '01980a5c-1c00-7000-8000-000000000015', '{"colour": "blue"}',               2900)
ON CONFLICT DO NOTHING;
