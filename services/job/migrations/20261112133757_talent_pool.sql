-- Talent pool and candidate invitations (ERD §6.6, §6.7; slice S16,
-- ADR-0028). The applicant search projection gains the talent columns fed
-- by findme.user.talent_profile_updated.v1: only rows with talent_visible
-- are searchable, and talent_version (the profile_version of the applied
-- event) makes an older event change nothing.

-- +goose Up
ALTER TABLE applicant_search_projection
    ADD COLUMN talent_visible         boolean NOT NULL DEFAULT false,
    ADD COLUMN full_name              text,
    ADD COLUMN headline               text,
    ADD COLUMN location_city          text,
    ADD COLUMN employment_types       jsonb   NOT NULL DEFAULT '[]',
    ADD COLUMN experience_levels      jsonb   NOT NULL DEFAULT '[]',
    ADD COLUMN talent_version         bigint  NOT NULL DEFAULT 0,
    ADD COLUMN talent_source_event_id uuid    UNIQUE;

CREATE INDEX idx_applicant_search_projection_talent
    ON applicant_search_projection (ats_score DESC NULLS LAST, updated_at DESC)
    WHERE talent_visible;

CREATE TABLE candidate_invitations (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid        NOT NULL REFERENCES organizations (id),
    user_id         uuid        NOT NULL,
    job_id          uuid        NOT NULL REFERENCES jobs (id),
    message         text,
    status          varchar(20) NOT NULL DEFAULT 'sent'
                    CHECK (status IN ('sent', 'accepted', 'declined', 'expired')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    expires_at      timestamptz NOT NULL,
    responded_at    timestamptz
);

CREATE UNIQUE INDEX idx_candidate_invitations_org_user_job ON candidate_invitations (organization_id, user_id, job_id);
CREATE INDEX idx_candidate_invitations_user ON candidate_invitations (user_id, status);

-- +goose Down
DROP TABLE candidate_invitations;
DROP INDEX idx_applicant_search_projection_talent;
ALTER TABLE applicant_search_projection
    DROP COLUMN talent_source_event_id,
    DROP COLUMN talent_version,
    DROP COLUMN experience_levels,
    DROP COLUMN employment_types,
    DROP COLUMN location_city,
    DROP COLUMN headline,
    DROP COLUMN full_name,
    DROP COLUMN talent_visible;
