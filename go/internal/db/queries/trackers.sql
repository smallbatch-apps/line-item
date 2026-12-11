-- name: UpsertConnection :one
INSERT INTO tracker_connections (org_id, tracker, site_url, cloud_id, access_token, refresh_token, token_expires_at, connected_by)
VALUES ($1, 'jira', $2, $3, $4, $5, $6, $7)
ON CONFLICT (org_id, tracker) DO UPDATE SET
    site_url = EXCLUDED.site_url, cloud_id = EXCLUDED.cloud_id,
    access_token = EXCLUDED.access_token, refresh_token = EXCLUDED.refresh_token,
    token_expires_at = EXCLUDED.token_expires_at, connected_by = EXCLUDED.connected_by
RETURNING id;

-- name: SetConnectionSetup :exec
UPDATE tracker_connections
SET cost_field_id = $2, webhook_ids = $3, webhook_projects = $4, webhook_expires_at = $5
WHERE id = $1;

-- name: SetWebhookExpiry :exec
UPDATE tracker_connections SET webhook_expires_at = $2 WHERE id = $1;

-- name: UpdateConnectionTokens :exec
UPDATE tracker_connections SET access_token = $2, refresh_token = $3, token_expires_at = $4 WHERE id = $1;

-- name: ConnectionByID :one
SELECT * FROM tracker_connections WHERE id = $1;

-- name: ConnectionForOrg :one
SELECT * FROM tracker_connections WHERE org_id = $1 AND tracker = 'jira';

-- name: AllConnections :many
SELECT * FROM tracker_connections ORDER BY created_at;

-- name: DeleteConnection :exec
DELETE FROM tracker_connections WHERE id = $1;

-- name: TouchSynced :exec
UPDATE tracker_connections SET last_synced_at = $2 WHERE id = $1;

-- name: RecordDelivery :execrows
INSERT INTO webhook_deliveries (connection_id, identifier) VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: UpsertWorkItem :exec
INSERT INTO work_items (org_id, key, title, status, parent_key, url, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (org_id, key) DO UPDATE SET
    title = EXCLUDED.title, status = EXCLUDED.status, parent_key = EXCLUDED.parent_key,
    url = EXCLUDED.url, updated_at = now();

-- name: WorkItemByKey :one
SELECT * FROM work_items WHERE org_id = $1 AND key = $2;

-- name: SetFieldValue :exec
UPDATE work_items SET field_value_pusd = $3 WHERE org_id = $1 AND key = $2;

-- name: WorkItemTree :many
-- The work item and everything beneath it.
WITH RECURSIVE tree(key) AS (
    SELECT @key::text
    UNION
    SELECT w.key FROM work_items w JOIN tree t ON w.parent_key = t.key WHERE w.org_id = @org_id
)
SELECT key::text FROM tree;

-- name: WorkItemAncestors :many
WITH RECURSIVE up(key) AS (
    SELECT @key::text
    UNION
    SELECT w.parent_key FROM work_items w JOIN up ON w.key = up.key
    WHERE w.org_id = @org_id AND w.parent_key <> ''
)
SELECT key::text FROM up WHERE key <> @key::text;

-- name: KeysWithUsageSince :many
SELECT DISTINCT work_item_key FROM usage_events
WHERE org_id = $1 AND received_at > $2 AND work_item_key <> '';

-- name: OrgSlug :one
SELECT slug FROM orgs WHERE id = $1;

-- name: WorkItemsByKeys :many
SELECT key, title, status, parent_key, url FROM work_items
WHERE org_id = @org_id AND key = ANY(@keys::text[]);

-- name: WorkItemsWithAncestors :many
WITH RECURSIVE up(key) AS (
    SELECT unnest(@keys::text[])
    UNION
    SELECT w.parent_key FROM work_items w JOIN up ON w.key = up.key
    WHERE w.org_id = @org_id AND w.parent_key <> ''
)
SELECT i.key, i.title, i.status, i.parent_key, i.url FROM work_items i
WHERE i.org_id = @org_id AND i.key IN (SELECT up.key FROM up);
