-- Tombstones of erased accounts (ERD §11.5, §15.4; slice S4). A late or
-- redelivered event about an erased user (a user.registered retried after
-- its user.deleted, a verification decision for a deleted owner) must not
-- re-create that user's data. Only the logical user ID is kept, and only
-- for as long as such an event can still arrive (stream max_age 7 days plus
-- the 14-day DLQ): rows older than 30 days are purged.

-- +goose Up
CREATE TABLE erased_users (
    user_id   uuid        PRIMARY KEY,
    erased_at timestamptz NOT NULL DEFAULT now()
);

COMMENT ON COLUMN erased_users.user_id IS 'logical ref auth.users.id';

CREATE INDEX idx_erased_users_erased_at ON erased_users (erased_at);

-- +goose Down
DROP TABLE erased_users;
