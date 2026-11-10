-- Notifications, contact projection, preferences and email log (ERD §11;
-- slice S4). user_id columns are logical references to auth.users.id.
--
-- Additions to ERD §11 made in S4 (recorded in the ERD):
--   email_logs.attempt_count, email_logs.next_attempt_at  the email worker
--     claims due queued rows and retries a provider failure with backoff
--     (NFR-403);
--   idx_email_logs_due, idx_notifications_created_at      worker claim and
--     retention purge (ERD §15.3).

-- +goose Up
CREATE TABLE notifications (
    id         uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid         NOT NULL,
    type       varchar(30)  NOT NULL CHECK (type IN ('application_status', 'job_alert', 'message', 'system', 'payment', 'organization_verified')),
    title      varchar(255) NOT NULL,
    body       text,
    data       jsonb,
    channel    varchar(10)  NOT NULL DEFAULT 'in_app' CHECK (channel IN ('in_app', 'email', 'both')),
    is_read    boolean      NOT NULL DEFAULT false,
    read_at    timestamptz,
    sent_at    timestamptz,
    created_at timestamptz  NOT NULL DEFAULT now()
);

COMMENT ON COLUMN notifications.user_id IS 'logical ref auth.users.id';

CREATE INDEX idx_notifications_user_unread ON notifications (user_id, is_read, created_at DESC);
CREATE INDEX idx_notifications_created_at ON notifications (created_at);

CREATE TABLE recipient_contacts (
    user_id         uuid         PRIMARY KEY,
    email           varchar(255) NOT NULL,
    source_event_id uuid         NOT NULL UNIQUE,
    updated_at      timestamptz  NOT NULL DEFAULT now()
);

COMMENT ON COLUMN recipient_contacts.user_id IS 'logical ref auth.users.id';

CREATE TABLE notification_preferences (
    user_id             uuid        PRIMARY KEY,
    email_notifications boolean     NOT NULL DEFAULT true,
    application_status  boolean     NOT NULL DEFAULT true,
    job_alerts          boolean     NOT NULL DEFAULT true,
    messages            boolean     NOT NULL DEFAULT true,
    system              boolean     NOT NULL DEFAULT true,
    updated_at          timestamptz NOT NULL DEFAULT now()
);

COMMENT ON COLUMN notification_preferences.user_id IS 'logical ref auth.users.id';

CREATE TABLE email_logs (
    id                  uuid         PRIMARY KEY DEFAULT uuidv7(),
    recipient_email     varchar(255) NOT NULL,
    subject             varchar(255) NOT NULL,
    template_name       varchar(100),
    template_data       jsonb,
    status              varchar(20)  NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'sent', 'failed', 'bounced')),
    provider_message_id varchar(255),
    error_message       text,
    attempt_count       int          NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
    next_attempt_at     timestamptz  NOT NULL DEFAULT now(),
    sent_at             timestamptz,
    created_at          timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_email_logs_status_created ON email_logs (status, created_at);
CREATE INDEX idx_email_logs_provider_message ON email_logs (provider_message_id);
CREATE INDEX idx_email_logs_due ON email_logs (next_attempt_at) WHERE status = 'queued';

-- +goose Down
DROP TABLE email_logs;
DROP TABLE notification_preferences;
DROP TABLE recipient_contacts;
DROP TABLE notifications;
