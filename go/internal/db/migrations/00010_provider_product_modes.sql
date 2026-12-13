-- +goose Up

-- Providers keep separate products for test and live mode.
ALTER TABLE provider_products
    ADD COLUMN mode text NOT NULL DEFAULT 'test' CHECK (mode IN ('test', 'live')),
    DROP CONSTRAINT provider_products_pkey,
    DROP CONSTRAINT provider_products_provider_product_id_key,
    ADD PRIMARY KEY (provider, mode, plan),
    ADD UNIQUE (provider, mode, product_id);

INSERT INTO provider_products (provider, mode, plan, product_id) VALUES
    ('dodo', 'live', 'small', 'pdt_0Nu0Efeb1NOm2QKK4z2Wi'),
    ('dodo', 'live', 'unlimited', 'pdt_0Nu0EfYo9IOmP8JuWR6RF');

-- +goose Down

DELETE FROM provider_products WHERE mode = 'live';
ALTER TABLE provider_products
    DROP CONSTRAINT provider_products_pkey,
    DROP CONSTRAINT provider_products_provider_mode_product_id_key,
    DROP COLUMN mode,
    ADD PRIMARY KEY (provider, plan),
    ADD UNIQUE (provider, product_id);
