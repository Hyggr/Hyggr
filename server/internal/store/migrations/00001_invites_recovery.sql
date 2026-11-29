-- +goose Up
CREATE TABLE invites (
    token TEXT PRIMARY KEY CHECK (btrim(token) <> ''),
    room_id TEXT NOT NULL CHECK (btrim(room_id) <> ''),
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX invites_active_room_id_idx
    ON invites (room_id)
    WHERE NOT revoked;

CREATE TABLE recovery (
    token TEXT PRIMARY KEY CHECK (btrim(token) <> ''),
    matrix_user_id TEXT NOT NULL CHECK (btrim(matrix_user_id) <> ''),
    email TEXT NOT NULL CHECK (btrim(email) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE recovery;
DROP TABLE invites;