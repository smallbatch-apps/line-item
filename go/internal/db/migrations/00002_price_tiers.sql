-- +goose Up

-- Money is integer pico-USD from here on: $1/MTok = 1,000,000 pUSD per token.
-- That keeps every list price, and the 1.1x US inference multiplier applied
-- to it, an exact integer.
DROP TABLE model_prices;

-- One row per model and tier. 'long' applies when a request's prompt (input,
-- cache writes and cache reads) exceeds applies_above_prompt_tokens; 'fast'
-- applies to fast-mode requests.
CREATE TABLE model_prices (
    model                      text NOT NULL,
    tier                       text NOT NULL CHECK (tier IN ('standard', 'long', 'fast')),
    applies_above_prompt_tokens bigint NOT NULL DEFAULT 0,
    input                      bigint NOT NULL,
    output                     bigint NOT NULL,
    cache_write_5m             bigint NOT NULL,
    cache_write_1h             bigint NOT NULL,
    cache_read                 bigint NOT NULL,
    web_search                 bigint NOT NULL,
    updated_at                 timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (model, tier)
);

ALTER TABLE usage_events
    ADD COLUMN speed         text NOT NULL DEFAULT '',
    ADD COLUMN inference_geo text NOT NULL DEFAULT '',
    ADD COLUMN price_tier    text;

-- +goose Down

ALTER TABLE usage_events DROP COLUMN speed, DROP COLUMN inference_geo, DROP COLUMN price_tier;
DROP TABLE model_prices;
CREATE TABLE model_prices (
    model          text PRIMARY KEY,
    input          bigint NOT NULL,
    output         bigint NOT NULL,
    cache_write_5m bigint NOT NULL,
    cache_write_1h bigint NOT NULL,
    cache_read     bigint NOT NULL,
    web_search     bigint NOT NULL,
    updated_at     timestamptz NOT NULL DEFAULT now()
);
