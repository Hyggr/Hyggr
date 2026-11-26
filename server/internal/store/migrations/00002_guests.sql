-- +goose Up
-- A guest account per name on an event's participant list. Whoever picks the
-- name from the invite link signs in with its access token, so the token is
-- kept as it is: it must be handed out again, on any device.
CREATE TABLE guests (
    room_id TEXT NOT NULL CHECK (btrim(room_id) <> ''),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    matrix_user_id TEXT NOT NULL UNIQUE CHECK (btrim(matrix_user_id) <> ''),
    access_token TEXT NOT NULL CHECK (btrim(access_token) <> ''),
    device_id TEXT NOT NULL CHECK (btrim(device_id) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (room_id, name)
);

-- +goose Down
DROP TABLE guests;
