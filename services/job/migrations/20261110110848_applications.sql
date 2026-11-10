-- Applications and the applicant search projection (ERD §6.5, §6.6, §12.3;
-- slice S8, ADR-0020).
--
-- user_id and resume_id are logical references to other schemas (no
-- cross-schema foreign key, ADR-0008). The resume_* columns describe Job's
-- own immutable copy of the resume taken at apply time (FR-341).
-- idempotency_key / idempotency_request_hash let a retried apply replay
-- its original response (ADR-0020); one application per user and job
-- (FR-333) makes the key unique without its own index.
-- The projection is fed only by events (§12.3); the AI columns stay empty
-- until the AI slices emit their events.

-- +goose Up
CREATE TABLE applications (
    id                       uuid         PRIMARY KEY DEFAULT uuidv7(),
    job_id                   uuid         NOT NULL REFERENCES jobs (id),
    user_id                  uuid         NOT NULL,
    status                   varchar(20)  NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'reviewed', 'shortlisted', 'interview', 'offered', 'rejected')),
    cover_letter             text,
    resume_id                uuid         NOT NULL,
    resume_object_key        varchar(500) NOT NULL,
    resume_object_version    varchar(255),
    resume_file_name         varchar(255) NOT NULL,
    resume_content_type      varchar(100) NOT NULL,
    resume_checksum_sha256   char(64)     NOT NULL,
    resume_url               varchar(500) NOT NULL,
    answers                  jsonb,
    idempotency_key          varchar(255),
    idempotency_request_hash char(64),
    applied_at               timestamptz  NOT NULL DEFAULT now(),
    status_updated_at        timestamptz  NOT NULL DEFAULT now(),
    created_at               timestamptz  NOT NULL DEFAULT now(),
    updated_at               timestamptz  NOT NULL DEFAULT now(),
    CHECK ((idempotency_key IS NULL) = (idempotency_request_hash IS NULL))
);

CREATE UNIQUE INDEX idx_applications_job_user ON applications (job_id, user_id);
CREATE INDEX idx_applications_user_status ON applications (user_id, status);
CREATE INDEX idx_applications_job_status ON applications (job_id, status, applied_at DESC);

CREATE TABLE applicant_search_projection (
    user_id                  uuid        PRIMARY KEY,
    skill_ids                jsonb       NOT NULL DEFAULT '[]',
    verified_skill_ids       jsonb       NOT NULL DEFAULT '[]',
    profile_version          bigint      NOT NULL DEFAULT 0,
    latest_resume_id         uuid,
    ats_score                smallint    CHECK (ats_score BETWEEN 0 AND 100),
    skill_badges             jsonb       NOT NULL DEFAULT '[]',
    profile_source_event_id  uuid        UNIQUE,
    analysis_source_event_id uuid        UNIQUE,
    badge_source_event_id    uuid        UNIQUE,
    updated_at               timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_applicant_search_projection_skill_ids ON applicant_search_projection USING GIN (skill_ids);
CREATE INDEX idx_applicant_search_projection_verified_skill_ids ON applicant_search_projection USING GIN (verified_skill_ids);
CREATE INDEX idx_applicant_search_projection_ats_score ON applicant_search_projection (ats_score DESC);

-- +goose Down
DROP TABLE applicant_search_projection;
DROP TABLE applications;
