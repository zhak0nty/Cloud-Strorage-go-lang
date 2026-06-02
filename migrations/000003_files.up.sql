CREATE TABLE files (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    folder_id   UUID         REFERENCES folders(id) ON DELETE SET NULL,
    name        VARCHAR(255) NOT NULL,
    size_bytes  BIGINT       NOT NULL DEFAULT 0,
    mime_type   VARCHAR(127) NOT NULL DEFAULT 'application/octet-stream',
    storage_key VARCHAR(512) NOT NULL,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_files_owner_id     ON files(owner_id);
CREATE INDEX idx_files_folder_id    ON files(folder_id);
CREATE INDEX idx_files_owner_folder ON files(owner_id, folder_id) WHERE NOT is_deleted;
CREATE INDEX idx_files_name_search  ON files USING gin(to_tsvector('simple', name));
