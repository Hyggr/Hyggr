-- +goose Up
-- The key pair (VAPID) this server signs push notifications with. Made on the
-- first start and kept: browsers' push subscriptions only accept this key, so
-- a new one would silently end every subscription. One row.
CREATE TABLE vapid_keys (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    public_key TEXT NOT NULL,
    private_key TEXT NOT NULL
);

-- +goose Down
DROP TABLE vapid_keys;
