-- Saved jobs, saved searches and job alerts (ERD §6.8–6.10; slice S9,
-- ADR-0021).
--
-- user_id is a logical reference to auth.users (no cross-schema foreign
-- key, ADR-0008). filter_params holds the GET /jobs filters. job_alerts
-- records every alert sent with the jobs it named; the GIN index serves the
-- "never alert a job twice to the same search" check.

-- +goose Up
CREATE TABLE saved_jobs (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid        NOT NULL,
    job_id     uuid        NOT NULL,
    saved_at   timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_saved_jobs_job_id FOREIGN KEY (job_id) REFERENCES jobs (id) ON DELETE CASCADE
);

COMMENT ON COLUMN saved_jobs.user_id IS 'logical ref auth.users.id';

CREATE UNIQUE INDEX idx_saved_jobs_user_job ON saved_jobs (user_id, job_id);
CREATE INDEX idx_saved_jobs_user_saved ON saved_jobs (user_id, saved_at DESC);

CREATE TABLE saved_searches (
    id              uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id         uuid         NOT NULL,
    name            varchar(100) NOT NULL,
    filter_params   jsonb        NOT NULL,
    alert_frequency varchar(10)  NOT NULL DEFAULT 'off'
        CHECK (alert_frequency IN ('instant', 'daily', 'weekly', 'off')),
    last_alert_at   timestamptz,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    CHECK (jsonb_typeof(filter_params) = 'object')
);

COMMENT ON COLUMN saved_searches.user_id IS 'logical ref auth.users.id';

CREATE INDEX idx_saved_searches_user ON saved_searches (user_id);
CREATE INDEX idx_saved_searches_alert_due ON saved_searches (alert_frequency, last_alert_at)
    WHERE alert_frequency <> 'off';

CREATE TABLE job_alerts (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    saved_search_id uuid        NOT NULL,
    jobs_snapshot   jsonb       NOT NULL,
    sent_at         timestamptz NOT NULL DEFAULT now(),
    created_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_job_alerts_saved_search_id FOREIGN KEY (saved_search_id) REFERENCES saved_searches (id) ON DELETE CASCADE,
    CHECK (jsonb_typeof(jobs_snapshot) = 'array')
);

CREATE INDEX idx_job_alerts_search ON job_alerts (saved_search_id, sent_at);
CREATE INDEX idx_job_alerts_sent ON job_alerts (sent_at);
CREATE INDEX idx_job_alerts_snapshot ON job_alerts USING gin (jobs_snapshot jsonb_path_ops);

-- +goose Down
DROP TABLE job_alerts;
DROP TABLE saved_searches;
DROP TABLE saved_jobs;
