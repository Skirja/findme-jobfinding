-- Ledger of MarkUserSkillVerified requests from AI (ERD §5.6; slice S14,
-- ADR-0026 §7). It is the replay source and audit evidence; user_skills
-- holds the latest verification state (its verification_* columns and
-- idx_user_skills_verification_key exist since the S2 migration). A ledger
-- row is deleted with its user skill, so re-adding a skill starts
-- unverified. assessment_id is a logical reference to ai.skill_assessments.

-- +goose Up
CREATE TABLE skill_verification_requests (
    id              uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_skill_id   uuid         NOT NULL REFERENCES user_skills (id) ON DELETE CASCADE,
    assessment_id   uuid         NOT NULL UNIQUE,
    idempotency_key varchar(255) NOT NULL UNIQUE,
    request_hash    char(64)     NOT NULL,
    score           smallint     NOT NULL CHECK (score BETWEEN 0 AND 100),
    verified        boolean      NOT NULL,
    created_at      timestamptz  NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE skill_verification_requests;
