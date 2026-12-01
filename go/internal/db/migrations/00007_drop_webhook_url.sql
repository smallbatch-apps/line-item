-- +goose Up

ALTER TABLE tracker_connections DROP COLUMN webhook_url;

-- +goose Down

ALTER TABLE tracker_connections ADD COLUMN webhook_url text NOT NULL DEFAULT '';
