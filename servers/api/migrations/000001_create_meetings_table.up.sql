CREATE TABLE meetings (
    id UUID PRIMARY KEY,
    title VARCHAR(255),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    host_token_hash VARCHAR(255) NOT NULL,
    settings_json JSONB DEFAULT '{}'
);
