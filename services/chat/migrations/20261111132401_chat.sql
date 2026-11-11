-- Conversations, messages and persisted presence (ERD §7; slice S11,
-- ADR-0023).
--
-- seeker_id, employer_id, sender_id and user_id are logical references to
-- auth.users; job_id to job.jobs and organization_id to job.organizations
-- (no cross-schema foreign keys, ADR-0008). organization_id is the employer's
-- company when the conversation was created (ADR-0023 §2).
-- messages.unread_notified_at records the unread email of FR-413 so a burst
-- is notified once (ADR-0023 §14). Live presence is in Valkey; the presence
-- table keeps the last state across restarts.

-- +goose Up
CREATE TABLE conversations (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    seeker_id       uuid        NOT NULL,
    employer_id     uuid        NOT NULL,
    organization_id uuid,
    job_id          uuid,
    status          varchar(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'archived', 'blocked')),
    last_message_at timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (seeker_id <> employer_id)
);

COMMENT ON COLUMN conversations.seeker_id IS 'logical ref auth.users.id';
COMMENT ON COLUMN conversations.employer_id IS 'logical ref auth.users.id';
COMMENT ON COLUMN conversations.organization_id IS 'logical ref job.organizations.id';
COMMENT ON COLUMN conversations.job_id IS 'logical ref job.jobs.id';

CREATE UNIQUE INDEX idx_conversations_seeker_employer_job
    ON conversations (seeker_id, employer_id, job_id) NULLS NOT DISTINCT;
CREATE INDEX idx_conversations_employer_last
    ON conversations (employer_id, (COALESCE(last_message_at, created_at)) DESC, id DESC);
CREATE INDEX idx_conversations_seeker_last
    ON conversations (seeker_id, (COALESCE(last_message_at, created_at)) DESC, id DESC);

CREATE TABLE messages (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    conversation_id    uuid        NOT NULL,
    sender_id          uuid        NOT NULL,
    content            text        NOT NULL,
    type               varchar(20) NOT NULL DEFAULT 'text'
        CHECK (type IN ('text', 'file', 'system')),
    metadata           jsonb,
    read_at            timestamptz,
    sent_at            timestamptz NOT NULL DEFAULT now(),
    created_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    unread_notified_at timestamptz,
    CONSTRAINT fk_messages_conversation_id FOREIGN KEY (conversation_id)
        REFERENCES conversations (id) ON DELETE CASCADE
);

COMMENT ON COLUMN messages.sender_id IS 'logical ref auth.users.id';
COMMENT ON COLUMN messages.metadata IS '{file_url, file_name, file_size, content_type}; file_url is an object key in findme-chat';

CREATE INDEX idx_messages_conversation_sent ON messages (conversation_id, sent_at DESC, id DESC);
-- Unread messages: the unread counts and the FR-413 sweep.
CREATE INDEX idx_messages_unread ON messages (conversation_id, sender_id)
    WHERE read_at IS NULL AND deleted_at IS NULL;
CREATE INDEX idx_messages_unread_due ON messages (sent_at)
    WHERE read_at IS NULL AND unread_notified_at IS NULL AND deleted_at IS NULL;

CREATE TABLE presence (
    user_id    uuid        PRIMARY KEY,
    status     varchar(10) NOT NULL CHECK (status IN ('online', 'offline', 'away')),
    last_seen  timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);

COMMENT ON COLUMN presence.user_id IS 'logical ref auth.users.id';

-- +goose Down
DROP TABLE presence;
DROP TABLE messages;
DROP TABLE conversations;
