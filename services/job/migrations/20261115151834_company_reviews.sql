-- Company reviews (ERD §6.11; slice S20, ADR-0032). user_id and moderated_by
-- are logical references to auth.users.id (no cross-schema foreign key,
-- ADR-0008). application_id is the offered application kept as evidence and
-- is cleared when retention removes the application. The category ratings
-- stay nullable as in the ERD; the API requires all four (ADR-0032 §3).
-- One review per seeker per company, whatever its status (ADR-0032 §2).

-- +goose Up
CREATE TABLE company_reviews (
    id                       uuid         PRIMARY KEY DEFAULT uuidv7(),
    organization_id          uuid         NOT NULL REFERENCES organizations (id),
    user_id                  uuid         NOT NULL,
    application_id           uuid         REFERENCES applications (id) ON DELETE SET NULL,
    rating_overall           smallint     NOT NULL CHECK (rating_overall BETWEEN 1 AND 5),
    rating_culture           smallint     CHECK (rating_culture BETWEEN 1 AND 5),
    rating_compensation      smallint     CHECK (rating_compensation BETWEEN 1 AND 5),
    rating_work_life_balance smallint     CHECK (rating_work_life_balance BETWEEN 1 AND 5),
    title                    varchar(255),
    body                     text         NOT NULL,
    status                   varchar(20)  NOT NULL DEFAULT 'pending'
                             CHECK (status IN ('pending', 'approved', 'rejected')),
    moderated_by             uuid,
    moderated_at             timestamptz,
    created_at               timestamptz  NOT NULL DEFAULT now(),
    updated_at               timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_company_reviews_org_status_created ON company_reviews (organization_id, status, created_at DESC);
-- The admin moderation queue: one status, oldest first (ADR-0032 §5).
CREATE INDEX idx_company_reviews_status_created ON company_reviews (status, created_at, id);
CREATE UNIQUE INDEX uq_company_reviews_org_user ON company_reviews (organization_id, user_id);

COMMENT ON TABLE company_reviews IS 'Company reviews by seekers with an offered application (FR-1101..FR-1104, ADR-0032)';
COMMENT ON COLUMN company_reviews.user_id IS 'Reviewer; logical ref auth.users.id';
COMMENT ON COLUMN company_reviews.moderated_by IS 'Admin of the last moderation decision; logical ref auth.users.id';

-- +goose Down
DROP TABLE IF EXISTS company_reviews;
