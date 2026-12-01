-- +goose Up
-- Someone signed in with their own account can claim a name on the list: they
-- join with that account, and the name's own account is left unused.
ALTER TABLE guests ADD COLUMN claimed_by TEXT CHECK (btrim(claimed_by) <> '');
-- An account can claim at most one name in an event.
CREATE UNIQUE INDEX guests_room_claimed_by ON guests (room_id, claimed_by);

-- +goose Down
DROP INDEX guests_room_claimed_by;
ALTER TABLE guests DROP COLUMN claimed_by;
