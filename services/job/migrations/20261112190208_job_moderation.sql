-- Admin job moderation (ERD §6.4; slice S17, ADR-0029 §5): the reason,
-- admin and time of the last moderation decision. moderated_by is a logical
-- reference to auth.users.id (no cross-schema foreign key, ADR-0008).

-- +goose Up
ALTER TABLE jobs
    ADD COLUMN moderation_reason text,
    ADD COLUMN moderated_by      uuid,
    ADD COLUMN moderated_at      timestamptz;

COMMENT ON COLUMN jobs.moderation_reason IS 'Reason of the last flag or removal (FR-713, ADR-0029 §5)';
COMMENT ON COLUMN jobs.moderated_by IS 'Admin of the last moderation decision; logical ref auth.users.id';
COMMENT ON COLUMN jobs.moderated_at IS 'Time of the last moderation decision';

-- +goose Down
ALTER TABLE jobs
    DROP COLUMN IF EXISTS moderated_at,
    DROP COLUMN IF EXISTS moderated_by,
    DROP COLUMN IF EXISTS moderation_reason;
