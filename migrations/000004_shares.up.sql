CREATE TYPE resource_type AS ENUM ('file', 'folder');
CREATE TYPE share_permission AS ENUM ('read', 'write');

CREATE TABLE shares (
    id            UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    resource_type resource_type   NOT NULL,
    resource_id   UUID            NOT NULL,
    owner_id      UUID            NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    shared_with_id UUID           REFERENCES users(id) ON DELETE CASCADE,
    token         VARCHAR(64)     NOT NULL UNIQUE,
    permission    share_permission NOT NULL DEFAULT 'read',
    expires_at    TIMESTAMPTZ,
    created_at    TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_shares_token    ON shares(token);
CREATE INDEX idx_shares_owner_id ON shares(owner_id);
