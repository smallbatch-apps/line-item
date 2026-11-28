-- +goose Up

ALTER TABLE users
    ADD COLUMN email      text NOT NULL DEFAULT '',
    ADD COLUMN avatar_url text NOT NULL DEFAULT '';

-- A sign-in identity from an OAuth provider. A user can have several.
CREATE TABLE user_identities (
    provider         text NOT NULL CHECK (provider IN ('github', 'google')),
    provider_user_id text NOT NULL,
    user_id          uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    email            text NOT NULL DEFAULT '',
    created_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, provider_user_id)
);

-- Browser sessions. Only the cookie value's SHA-256 is stored.
CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);

-- Invite links: single-use, expiring, not bound to an email. The link is
-- the credential, so only its hash is stored.
CREATE TABLE invites (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash bytea NOT NULL UNIQUE,
    org_id     uuid NOT NULL REFERENCES orgs (id) ON DELETE CASCADE,
    created_by uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    used_by    uuid REFERENCES users (id)
);

-- CLI device login: the CLI holds device_code (hashed here) and shows the
-- person user_code to approve in the browser.
CREATE TABLE device_codes (
    device_code_hash bytea PRIMARY KEY,
    user_code        text NOT NULL UNIQUE,
    client_name      text NOT NULL DEFAULT '',
    created_at       timestamptz NOT NULL DEFAULT now(),
    expires_at       timestamptz NOT NULL,
    approved_by      uuid REFERENCES users (id) ON DELETE CASCADE,
    consumed_at      timestamptz
);

ALTER TABLE api_tokens ADD COLUMN label text NOT NULL DEFAULT '';

-- +goose Down

ALTER TABLE api_tokens DROP COLUMN label;
DROP TABLE device_codes;
DROP TABLE invites;
DROP TABLE sessions;
DROP TABLE user_identities;
ALTER TABLE users DROP COLUMN email, DROP COLUMN avatar_url;
