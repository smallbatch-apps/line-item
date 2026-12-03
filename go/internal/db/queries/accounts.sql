-- name: UserByIdentity :one
SELECT user_id FROM user_identities WHERE provider = $1 AND provider_user_id = $2;

-- name: CreateUserWithProfile :one
INSERT INTO users (name, email, avatar_url) VALUES ($1, $2, $3) RETURNING id;

-- name: CreateIdentity :exec
INSERT INTO user_identities (provider, provider_user_id, user_id, email) VALUES ($1, $2, $3, $4);

-- name: UpdateProfile :exec
UPDATE users SET name = $2, email = $3, avatar_url = $4 WHERE id = $1;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: SessionUser :one
SELECT u.id, u.name, u.email, u.avatar_url
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: UserOrgs :many
SELECT o.id, o.slug, o.name, m.role
FROM org_members m JOIN orgs o ON o.id = m.org_id
WHERE m.user_id = $1
ORDER BY o.name;

-- name: OrgForMember :one
SELECT o.id, o.slug, o.name, m.role
FROM orgs o JOIN org_members m ON m.org_id = o.id
WHERE o.slug = $1 AND m.user_id = $2;

-- name: OrgMembers :many
SELECT u.id, u.name, u.email, u.avatar_url, m.role, m.created_at
FROM org_members m JOIN users u ON u.id = m.user_id
WHERE m.org_id = $1
ORDER BY m.created_at, m.user_id;

-- name: RemoveMember :exec
DELETE FROM org_members WHERE org_id = $1 AND user_id = $2;

-- name: AddMemberIfAbsent :exec
INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'member')
ON CONFLICT (org_id, user_id) DO NOTHING;

-- name: CreateInvite :exec
INSERT INTO invites (token_hash, org_id, created_by, expires_at) VALUES ($1, $2, $3, $4);

-- name: InviteByToken :one
SELECT i.id, i.org_id, o.slug, o.name, i.expires_at, i.used_at
FROM invites i JOIN orgs o ON o.id = i.org_id
WHERE i.token_hash = $1;

-- name: UseInvite :execrows
UPDATE invites SET used_at = now(), used_by = $2
WHERE id = $1 AND used_at IS NULL AND expires_at > now();

-- name: UserTokens :many
SELECT t.id, t.label, t.created_at, t.last_used_at
FROM api_tokens t
WHERE t.org_id = $1 AND t.user_id = $2 AND t.revoked_at IS NULL
ORDER BY t.created_at DESC;

-- name: RevokeToken :execrows
UPDATE api_tokens SET revoked_at = now()
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: CreateLabeledToken :exec
INSERT INTO api_tokens (org_id, user_id, token_hash, label) VALUES ($1, $2, $3, $4);

-- name: CreateDeviceCode :exec
INSERT INTO device_codes (device_code_hash, user_code, client_name, expires_at) VALUES ($1, $2, $3, $4);

-- name: ApproveDeviceCode :execrows
UPDATE device_codes SET approved_by = $2
WHERE user_code = $1 AND approved_by IS NULL AND consumed_at IS NULL AND expires_at > now();

-- name: DeviceCodeByHash :one
SELECT user_code, client_name, expires_at, approved_by, consumed_at
FROM device_codes WHERE device_code_hash = $1;

-- name: ConsumeDeviceCode :execrows
UPDATE device_codes SET consumed_at = now()
WHERE device_code_hash = $1 AND consumed_at IS NULL AND approved_by IS NOT NULL;
