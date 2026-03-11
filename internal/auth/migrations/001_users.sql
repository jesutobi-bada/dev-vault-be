-- +goose Up
-- Users
CREATE TABLE users (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email          VARCHAR(255) UNIQUE,
    github_id      VARCHAR(100) UNIQUE,
    google_id      VARCHAR(100) UNIQUE,
    first_name     VARCHAR(100),
    last_name      VARCHAR(100),
    avatar_url     TEXT,
    api_key_hash   TEXT UNIQUE,
    api_key_prefix VARCHAR(15),
    api_key_name   VARCHAR(100),
    api_key_last_used TIMESTAMP,
    created_at     TIMESTAMP DEFAULT NOW(),
    updated_at     TIMESTAMP DEFAULT NOW()
);

-- +goose Down
DROP TABLE users;