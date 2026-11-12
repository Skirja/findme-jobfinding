-- Job recommendations and their regeneration runs (ERD §9.5–9.6,
-- FR-601–FR-607, ADR-0025 §5, §7). job_snapshot holds the display data
-- taken at generation time; AI keeps no job projection.

-- +goose Up
CREATE TABLE job_recommendations (
    id             uuid          PRIMARY KEY DEFAULT uuidv7(),
    user_id        uuid          NOT NULL,
    job_id         uuid          NOT NULL,
    match_score    numeric(5, 2) NOT NULL CHECK (match_score BETWEEN 0 AND 100),
    match_reasons  jsonb,
    matched_skills jsonb,
    gap_skills     jsonb,
    job_snapshot   jsonb         NOT NULL,
    is_dismissed   boolean       NOT NULL DEFAULT false,
    generated_at   timestamptz   NOT NULL DEFAULT now(),
    created_at     timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT uq_job_recommendations_user_job UNIQUE (user_id, job_id)
);

CREATE INDEX idx_job_recommendations_user_score ON job_recommendations (user_id, match_score DESC);
CREATE INDEX idx_job_recommendations_job ON job_recommendations (job_id);

CREATE TABLE recommendation_runs (
    user_id        uuid        PRIMARY KEY,
    profile_hash   char(64)    NOT NULL,
    generated_at   timestamptz NOT NULL,
    invalidated_at timestamptz
);

CREATE INDEX idx_recommendation_runs_generated ON recommendation_runs (generated_at);

-- +goose Down
DROP TABLE recommendation_runs;
DROP TABLE job_recommendations;
