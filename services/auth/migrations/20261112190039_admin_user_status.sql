-- Suspension end and moderation reason of an account (ERD §4.1, slice S17,
-- ADR-0029 §2-3). A suspended account whose suspended_until has passed is
-- set back to active at login or refresh (lazy expiry).

-- +goose Up
ALTER TABLE users
    ADD COLUMN suspended_until timestamptz,
    ADD COLUMN status_reason   text;

-- +goose Down
ALTER TABLE users
    DROP COLUMN status_reason,
    DROP COLUMN suspended_until;
