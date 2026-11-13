-- Append-only audit log of admin moderation actions (ERD §10.2, FR-721,
-- ADR-0029 §7). Admin writes a row after the owning service accepted the
-- action; old_value and new_value hold statuses only.

-- +goose Up
CREATE TABLE moderation_logs (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    admin_id    uuid        NOT NULL,
    action      varchar(20) NOT NULL
        CONSTRAINT chk_moderation_logs_action
        CHECK (action IN ('approve', 'reject', 'suspend', 'ban', 'verify', 'delete', 'restore', 'flag')),
    entity_type varchar(20) NOT NULL,
    entity_id   uuid        NOT NULL,
    old_value   jsonb,
    new_value   jsonb,
    note        text,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_moderation_logs_entity ON moderation_logs (entity_type, entity_id, created_at DESC);
CREATE INDEX idx_moderation_logs_admin ON moderation_logs (admin_id, created_at DESC);

COMMENT ON TABLE moderation_logs IS 'Append-only audit log of admin moderation actions (ERD 10.2).';
COMMENT ON COLUMN moderation_logs.admin_id IS 'Logical ref to auth.users.id (the acting admin); no cross-schema FK.';
COMMENT ON COLUMN moderation_logs.entity_type IS 'user, organization, job or report; validated by the Admin service.';
COMMENT ON COLUMN moderation_logs.entity_id IS 'Polymorphic logical ref by entity_type (auth.users, job.organizations, job.jobs, admin.reports).';
COMMENT ON COLUMN moderation_logs.old_value IS 'State before the action, statuses only (no personal data).';
COMMENT ON COLUMN moderation_logs.new_value IS 'State after the action, statuses only (no personal data).';

-- +goose Down
DROP TABLE moderation_logs;
