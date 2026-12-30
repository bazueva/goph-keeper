-- +goose Up
CREATE TABLE vaults
(
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       BIGINT NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    encrypted_key BYTEA NOT NULL,
    salt          BYTEA NOT NULL,
    argon_time    INTEGER NOT NULL,
    argon_memory  INTEGER NOT NULL,
    argon_threads INTEGER NOT NULL,
    argon_key_len INTEGER NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE vaults;
