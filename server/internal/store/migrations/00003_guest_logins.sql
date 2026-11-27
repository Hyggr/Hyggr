-- +goose Up
-- Guests are now normal accounts whose password the server derives from the
-- shared secret, and it logs in afresh for each device. So no login is kept.
-- Rows made before were Matrix guest accounts, which can't be logged in to
-- that way, so they go.
DELETE FROM guests;
ALTER TABLE guests DROP COLUMN access_token, DROP COLUMN device_id;

-- +goose Down
ALTER TABLE guests ADD COLUMN access_token TEXT, ADD COLUMN device_id TEXT;
