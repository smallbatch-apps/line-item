-- name: TokenOwner :one
UPDATE api_tokens SET last_used_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL
RETURNING org_id, user_id;

-- name: Whoami :one
SELECT o.slug AS org_slug, o.name AS org_name, u.name AS user_name, m.role
FROM orgs o
JOIN org_members m ON m.org_id = o.id
JOIN users u ON u.id = m.user_id
WHERE o.id = @org_id AND u.id = @user_id;
