-- Skill assessments and badges (ERD §9.3–9.4, FR-631–FR-638, ADR-0026).
-- One assessment per user and profile skill, created lazily on listing; the
-- open session (session_id, expires_at) lives on the row, and the questions
-- are stored with their correct index. One badge per assessment.

-- +goose Up
CREATE TABLE skill_assessments (
    id            uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id       uuid         NOT NULL,
    skill_id      uuid         NOT NULL,
    title         varchar(255) NOT NULL,
    questions     jsonb        NOT NULL DEFAULT '[]',
    score         int          CHECK (score BETWEEN 0 AND 100),
    best_score    int          CHECK (best_score BETWEEN 0 AND 100),
    passed        boolean      NOT NULL DEFAULT false,
    max_attempts  int          NOT NULL DEFAULT 3 CHECK (max_attempts > 0),
    attempts_used int          NOT NULL DEFAULT 0 CHECK (attempts_used >= 0),
    session_id    uuid,
    started_at    timestamptz,
    expires_at    timestamptz,
    completed_at  timestamptz,
    created_at    timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT uq_skill_assessments_user_skill UNIQUE (user_id, skill_id),
    CONSTRAINT ck_skill_assessments_session CHECK (session_id IS NULL OR expires_at IS NOT NULL)
);

CREATE TABLE skill_badges (
    id                  uuid         PRIMARY KEY DEFAULT uuidv7(),
    assessment_id       uuid         NOT NULL REFERENCES skill_assessments (id),
    user_id             uuid         NOT NULL,
    skill_id            uuid         NOT NULL,
    badge_url           varchar(500),
    score               int          NOT NULL CHECK (score BETWEEN 0 AND 100),
    verification_status varchar(20)  NOT NULL DEFAULT 'pending'
        CHECK (verification_status IN ('pending', 'verified', 'skill_missing')),
    issued_at           timestamptz  NOT NULL DEFAULT now(),
    created_at          timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT uq_skill_badges_assessment UNIQUE (assessment_id)
);

CREATE INDEX idx_skill_badges_user ON skill_badges (user_id);

-- +goose Down
DROP TABLE skill_badges;
DROP TABLE skill_assessments;
