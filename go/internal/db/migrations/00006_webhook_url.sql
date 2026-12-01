-- +goose Up

-- The URL each connection's webhook was registered with, so a change of
-- public address (APP_URL) re-registers it.
ALTER TABLE tracker_connections ADD COLUMN webhook_url text NOT NULL DEFAULT '';

-- +goose Down

ALTER TABLE tracker_connections DROP COLUMN webhook_url;
