-- +goose Up
CREATE TYPE user_data_type AS ENUM (
    'credentials',
    'text',
    'binary',
    'card'
);

CREATE TABLE user_data
(
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type           user_data_type NOT NULL,
    encrypted_data BYTEA,
    nonce          BYTEA NOT NULL,
    file_path      VARCHAR(255),
    version        INTEGER NOT NULL DEFAULT 1,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_data_user_id ON user_data (user_id);

-- +goose Down
DROP TABLE user_data;
DROP TYPE user_data_type;
