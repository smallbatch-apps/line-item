-- +goose Up

-- One tracker connection per org. Tokens are encrypted by the server with a
-- key that lives only in its environment; the database never sees them in
-- the clear.
CREATE TABLE tracker_connections (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id                uuid NOT NULL REFERENCES orgs (id) ON DELETE CASCADE,
    tracker               text NOT NULL CHECK (tracker IN ('jira')),
    site_url              text NOT NULL,
    cloud_id              text NOT NULL,
    access_token          bytea NOT NULL,
    refresh_token         bytea NOT NULL,
    token_expires_at      timestamptz NOT NULL,
    cost_field_id         text NOT NULL DEFAULT '',
    webhook_ids           bigint[] NOT NULL DEFAULT '{}',
    webhook_projects      text[] NOT NULL DEFAULT '{}',
    webhook_expires_at    timestamptz,
    last_synced_at        timestamptz NOT NULL DEFAULT now(),
    connected_by          uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, tracker)
);

-- What the tracker says about each work item, kept by the adapter. Usage rows
-- only store the leaf key; rollups walk parent_key at read time.
CREATE TABLE work_items (
    org_id           uuid NOT NULL REFERENCES orgs (id) ON DELETE CASCADE,
    key              text NOT NULL,
    title            text NOT NULL DEFAULT '',
    status           text NOT NULL DEFAULT '',
    parent_key       text NOT NULL DEFAULT '',
    url              text NOT NULL DEFAULT '',
    field_value_pusd bigint,
    updated_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, key)
);

CREATE INDEX work_items_parent ON work_items (org_id, parent_key);

-- Webhook deliveries already handled, so Jira's retries don't post twice.
CREATE TABLE webhook_deliveries (
    connection_id uuid NOT NULL REFERENCES tracker_connections (id) ON DELETE CASCADE,
    identifier    text NOT NULL,
    received_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (connection_id, identifier)
);

-- +goose Down

DROP TABLE webhook_deliveries;
DROP TABLE work_items;
DROP TABLE tracker_connections;
