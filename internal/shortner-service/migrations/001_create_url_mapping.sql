CREATE TABLE IF NOT EXISTS url_mapping (
    id BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(16) NOT NULL UNIQUE,
    original_url TEXT NOT NULL,
    owner_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    clicks BIGINT NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_url_mapping_short_code ON url_mapping(short_code);
CREATE INDEX IF NOT EXISTS idx_url_mapping_owner_id ON url_mapping(owner_id);