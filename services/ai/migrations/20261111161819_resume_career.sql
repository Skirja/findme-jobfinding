-- Resume analyses and career paths (ERD §9.1–9.2, FR-611–FR-625,
-- ADR-0024 §10). AI never sees the resume object key: the file name and
-- checksum identify the analyzed version.

-- +goose Up
CREATE TABLE resume_analyses (
    id                     uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id                uuid         NOT NULL,
    resume_id              uuid,
    resume_file_name       varchar(255) NOT NULL,
    resume_checksum_sha256 char(64)     NOT NULL,
    ats_score              int          NOT NULL CHECK (ats_score BETWEEN 0 AND 100),
    score_breakdown        jsonb        NOT NULL,
    suggestions            jsonb,
    keywords_found         jsonb,
    keywords_missing       jsonb,
    format_issues          jsonb,
    language               varchar(2)   NOT NULL DEFAULT 'id' CHECK (language IN ('id', 'en')),
    ai_raw_response        text,
    analyzed_at            timestamptz  NOT NULL DEFAULT now(),
    created_at             timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_resume_analyses_user_analyzed ON resume_analyses (user_id, analyzed_at DESC);

CREATE TABLE career_paths (
    id              uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id         uuid         NOT NULL,
    target_role     varchar(255) NOT NULL,
    current_skills  jsonb,
    gap_skills      jsonb,
    suggested_path  jsonb,
    resources       jsonb,
    language        varchar(2)   NOT NULL DEFAULT 'id' CHECK (language IN ('id', 'en')),
    ai_raw_response text,
    generated_at    timestamptz  NOT NULL DEFAULT now(),
    created_at      timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_career_paths_user_generated ON career_paths (user_id, generated_at DESC);

-- +goose Down
DROP TABLE career_paths;
DROP TABLE resume_analyses;
