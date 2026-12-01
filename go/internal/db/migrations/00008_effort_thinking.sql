-- +goose Up

-- effort is the reasoning level the call ran at (low, medium, high…).
-- thinking_tokens is the part of output_tokens spent reasoning before the
-- visible reply; it's billed as output, so it isn't priced separately.
ALTER TABLE usage_events
    ADD COLUMN effort          text   NOT NULL DEFAULT '',
    ADD COLUMN thinking_tokens bigint NOT NULL DEFAULT 0;

-- +goose Down

ALTER TABLE usage_events DROP COLUMN effort, DROP COLUMN thinking_tokens;
