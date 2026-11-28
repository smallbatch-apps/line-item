-- +goose Up

-- List prices from https://platform.claude.com/docs/en/about-claude/pricing,
-- read 2026-11-28. Pico-USD per token; web search is per request ($10 per 1,000).
-- Fast-mode rows apply the caching multipliers to the fast input price.
-- Model IDs are the ones confirmed in the docs or seen in transcripts; any
-- other model is stored with a null cost until a row is added.
-- A price change is a new migration that upserts the changed rows.

INSERT INTO model_prices (model, tier, applies_above_prompt_tokens, input, cache_write_5m, cache_write_1h, cache_read, output, web_search) VALUES
    ('claude-fable-5-2', 'standard', 0, 8000000, 10000000, 16000000, 200000, 40000000, 10000000000),
    ('claude-fable-5-2', 'fast', 0, 16000000, 20000000, 32000000, 400000, 80000000, 10000000000),
    ('claude-opus-5-5', 'standard', 0, 4000000, 5000000, 8000000, 200000, 20000000, 10000000000),
    ('claude-opus-5-5', 'fast', 0, 8000000, 10000000, 16000000, 400000, 40000000, 10000000000),
    ('claude-sonnet-5-5', 'standard', 0, 2000000, 2500000, 4000000, 100000, 10000000, 10000000000),
    ('claude-haiku-5-5', 'standard', 0, 100000, 125000, 200000, 10000, 500000, 10000000000),
    ('claude-haiku-5-5', 'long', 100000, 500000, 625000, 1000000, 50000, 2500000, 10000000000),
    ('claude-sonnet-5', 'standard', 0, 2000000, 2500000, 4000000, 200000, 10000000, 10000000000),
    ('claude-haiku-4-5-20251001', 'standard', 0, 1000000, 1250000, 2000000, 100000, 5000000, 10000000000)
ON CONFLICT (model, tier) DO UPDATE SET
    applies_above_prompt_tokens = EXCLUDED.applies_above_prompt_tokens,
    input = EXCLUDED.input,
    cache_write_5m = EXCLUDED.cache_write_5m,
    cache_write_1h = EXCLUDED.cache_write_1h,
    cache_read = EXCLUDED.cache_read,
    output = EXCLUDED.output,
    web_search = EXCLUDED.web_search,
    updated_at = now();

-- +goose Down

DELETE FROM model_prices;
