-- +goose Up

CREATE TABLE orgs (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       text NOT NULL UNIQUE,
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE org_members (
    org_id     uuid NOT NULL REFERENCES orgs (id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role       text NOT NULL CHECK (role IN ('admin', 'member')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, user_id)
);

-- One token per (user, org): the tenant is derived from the token alone.
CREATE TABLE api_tokens (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL,
    user_id      uuid NOT NULL,
    token_hash   bytea NOT NULL UNIQUE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at   timestamptz,
    FOREIGN KEY (org_id, user_id) REFERENCES org_members (org_id, user_id) ON DELETE CASCADE
);

-- Rates in nano-USD per token (per request for web search). Every list
-- price is a multiple of $0.01/MTok = 10 nano-USD/token, so cost math is
-- exact integer arithmetic.
CREATE TABLE model_prices (
    model             text PRIMARY KEY,
    input             bigint NOT NULL,
    output            bigint NOT NULL,
    cache_write_5m    bigint NOT NULL,
    cache_write_1h    bigint NOT NULL,
    cache_read        bigint NOT NULL,
    web_search        bigint NOT NULL,
    updated_at        timestamptz NOT NULL DEFAULT now()
);

-- One row per model inference. Rates are stamped at write time and never
-- recomputed; they stay null for a model with no price yet.
CREATE TABLE usage_events (
    org_id              uuid NOT NULL REFERENCES orgs (id) ON DELETE CASCADE,
    id                  text NOT NULL,
    user_id             uuid NOT NULL REFERENCES users (id),
    session_id          text NOT NULL,
    agent               text NOT NULL,
    subagent_id         text NOT NULL DEFAULT '',
    subagent_type       text NOT NULL DEFAULT '',
    skill               text NOT NULL DEFAULT '',
    repo                text NOT NULL DEFAULT '',
    work_item_key       text NOT NULL DEFAULT '',
    model               text NOT NULL,
    occurred_at         timestamptz NOT NULL,
    output_category     text NOT NULL,

    input_tokens          bigint NOT NULL,
    output_tokens         bigint NOT NULL,
    cache_write_5m_tokens bigint NOT NULL,
    cache_write_1h_tokens bigint NOT NULL,
    cache_read_tokens     bigint NOT NULL,
    web_search_requests   bigint NOT NULL,
    web_fetch_requests    bigint NOT NULL,

    rate_input          bigint,
    rate_output         bigint,
    rate_cache_write_5m bigint,
    rate_cache_write_1h bigint,
    rate_cache_read     bigint,
    rate_web_search     bigint,
    output_cost         bigint,
    web_search_cost     bigint,

    received_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, id)
);

CREATE INDEX usage_events_work_item ON usage_events (org_id, work_item_key);
CREATE INDEX usage_events_occurred ON usage_events (org_id, occurred_at);

-- An event's input-side tokens split by category; they sum to the event's
-- input-side totals.
CREATE TABLE usage_shares (
    org_id                uuid NOT NULL,
    event_id              text NOT NULL,
    category              text NOT NULL,
    input_tokens          bigint NOT NULL,
    cache_write_5m_tokens bigint NOT NULL,
    cache_write_1h_tokens bigint NOT NULL,
    cache_read_tokens     bigint NOT NULL,
    cost                  bigint,
    PRIMARY KEY (org_id, event_id, category),
    FOREIGN KEY (org_id, event_id) REFERENCES usage_events (org_id, id) ON DELETE CASCADE
);

-- +goose Down

DROP TABLE usage_shares;
DROP TABLE usage_events;
DROP TABLE model_prices;
DROP TABLE api_tokens;
DROP TABLE org_members;
DROP TABLE users;
DROP TABLE orgs;
