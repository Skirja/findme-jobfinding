-- Student affiliations with campus organizations (ERD §5.10; slice S10,
-- ADR-0022). campus_organization_id is a logical reference to
-- job.organizations (checked through Job gRPC); verified_by is the campus
-- member who decided. evidence_url holds a Garage object key and is cleared
-- 30 days after the decision (ERD §15.3).
--
-- Additions to ERD §5.10 made in S10 (recorded in the ERD):
--   idx_student_affiliations_profile_campus_open  at most one pending or
--                                                 verified affiliation per
--                                                 seeker and campus;
--   idx_student_affiliations_evidence_due         the evidence retention sweep.

-- +goose Up
CREATE TABLE student_affiliations (
    id                     uuid         PRIMARY KEY DEFAULT uuidv7(),
    profile_id             uuid         NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    campus_organization_id uuid         NOT NULL,
    student_number         varchar(100) NOT NULL,
    academic_email         varchar(255),
    evidence_url           varchar(500),
    status                 varchar(20)  NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'rejected')),
    verified_by            uuid,
    verified_at            timestamptz,
    rejection_reason       text,
    created_at             timestamptz  NOT NULL DEFAULT now(),
    updated_at             timestamptz  NOT NULL DEFAULT now(),
    CHECK ((status = 'pending') = (verified_at IS NULL))
);

CREATE UNIQUE INDEX idx_student_affiliations_profile_campus_number
    ON student_affiliations (profile_id, campus_organization_id, student_number);
CREATE UNIQUE INDEX idx_student_affiliations_profile_campus_open
    ON student_affiliations (profile_id, campus_organization_id) WHERE status IN ('pending', 'verified');
CREATE INDEX idx_student_affiliations_campus_status
    ON student_affiliations (campus_organization_id, status);
CREATE INDEX idx_student_affiliations_evidence_due
    ON student_affiliations (verified_at) WHERE evidence_url IS NOT NULL AND status <> 'pending';

-- +goose Down
DROP TABLE student_affiliations;
