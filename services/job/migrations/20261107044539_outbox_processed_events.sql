-- Outbox and inbox tables of the service schema (ERD §13). They exist in
-- every schema; a service with no producer or consumer keeps them empty.

-- +goose Up
CREATE TABLE outbox_events (
    id              uuid PRIMARY KEY,
    aggregate_type  varchar(50)  NOT NULL,
    aggregate_id    uuid         NOT NULL,
    subject         varchar(150) NOT NULL,
    payload         jsonb        NOT NULL,
    attempt_count   int          NOT NULL DEFAULT 0,
    next_attempt_at timestamptz  NOT NULL DEFAULT now(),
    last_error      text,
    published_at    timestamptz,
    created_at      timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_outbox_events_pending ON outbox_events (next_attempt_at) WHERE published_at IS NULL;
CREATE INDEX idx_outbox_events_published ON outbox_events (published_at) WHERE published_at IS NOT NULL;

CREATE TABLE processed_events (
    consumer     varchar(100) NOT NULL,
    event_id     uuid         NOT NULL,
    subject      varchar(150) NOT NULL,
    processed_at timestamptz  NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, event_id)
);

CREATE INDEX idx_processed_events_processed_at ON processed_events (processed_at);

-- +goose Down
DROP TABLE processed_events;
DROP TABLE outbox_events;
