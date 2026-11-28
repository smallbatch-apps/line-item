-- name: CreateOrg :one
INSERT INTO orgs (slug, name) VALUES ($1, $2) RETURNING id;

-- name: CreateUser :one
INSERT INTO users (name) VALUES ($1) RETURNING id;

-- name: AddMember :exec
INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, $3);

-- name: CreateToken :exec
INSERT INTO api_tokens (org_id, user_id, token_hash) VALUES ($1, $2, $3);
