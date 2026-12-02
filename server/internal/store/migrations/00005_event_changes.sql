-- +goose Up
-- Where the server's sync with Synapse got to, so a restart neither misses nor
-- repeats a change. One row.
CREATE TABLE sync_position (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    next_batch TEXT NOT NULL
);

-- Events whose date or place changed and whose members haven't been emailed
-- yet: the date and place before the first change, who changed them, and when
-- to send (a while after the last change).
CREATE TABLE event_changes (
    room_id TEXT PRIMARY KEY CHECK (btrim(room_id) <> ''),
    old_date TEXT,
    old_end_date TEXT,
    old_location TEXT,
    changed_by TEXT[] NOT NULL,
    due_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE event_changes;
DROP TABLE sync_position;
