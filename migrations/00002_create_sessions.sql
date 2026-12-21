-- +goose Up
CREATE TABLE sessions
(
    id                 UUID PRIMARY KEY,
    user_id            BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    refresh_token_hash BYTEA       NOT NULL UNIQUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at         TIMESTAMPTZ NOT NULL

    CONSTRAINT sessions_refresh_token_hash_check
        CHECK (octet_length(refresh_token_hash) = 32)
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);

-- +goose Down
DROP TABLE sessions;