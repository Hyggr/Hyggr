-- Accounts are recovered by email through Synapse, which keeps the addresses.
-- +goose Up
DROP TABLE recovery;

-- +goose Down
CREATE TABLE recovery (
    token TEXT PRIMARY KEY CHECK (btrim(token) <> ''),
    matrix_user_id TEXT NOT NULL CHECK (btrim(matrix_user_id) <> ''),
    email TEXT NOT NULL CHECK (btrim(email) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
