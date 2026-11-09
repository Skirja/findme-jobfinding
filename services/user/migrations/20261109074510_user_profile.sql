-- Seeker profile tables (ERD §5.1–5.5, §5.7–5.9; slice S2). Student
-- affiliations (S10) and skill verification requests (S14) are added by
-- their slices. Every *_url / *_key column holds a Garage object key, never
-- a presigned URL (ERD §1.10).
--
-- Additions to ERD §5 made in S2 (recorded in the ERD):
--   profiles.role             the account role from findme.user.registered.v1,
--                             so the authorized read covers seekers only;
--   profiles.profile_version  monotonic version of the skill profile carried
--                             by findme.user.skill_profile_updated.v1;
--   experiences.company_name  named as in SRS FR-205 and API §5.6;
--   resumes.checksum_sha256   integrity of the stored file, for the apply
--                             snapshot (GetApplicationResume, FR-341);
--   resumes.updated_at        the primary flag and parse state change.

-- +goose Up
CREATE TABLE profiles (
    id                   uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id              uuid         NOT NULL,
    role                 varchar(20)  NOT NULL CHECK (role IN ('seeker', 'employer', 'campus')),
    full_name            varchar(255) NOT NULL,
    phone                varchar(20),
    bio                  text,
    location_city        varchar(100),
    location_province    varchar(100),
    avatar_url           varchar(500),
    headline             varchar(255),
    language             varchar(2)   NOT NULL DEFAULT 'id' CHECK (language IN ('id', 'en')),
    profile_completeness int          NOT NULL DEFAULT 0 CHECK (profile_completeness BETWEEN 0 AND 100),
    profile_version      bigint       NOT NULL DEFAULT 0 CHECK (profile_version >= 0),
    social_links         jsonb,
    preferences          jsonb,
    created_at           timestamptz  NOT NULL DEFAULT now(),
    updated_at           timestamptz  NOT NULL DEFAULT now(),
    deleted_at           timestamptz
);

CREATE UNIQUE INDEX idx_profiles_user ON profiles (user_id);

CREATE TABLE educations (
    id             uuid         PRIMARY KEY DEFAULT uuidv7(),
    profile_id     uuid         NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    institution    varchar(255) NOT NULL,
    degree         varchar(20)  NOT NULL,
    field_of_study varchar(255),
    gpa            varchar(5),
    start_date     date         NOT NULL,
    end_date       date,
    is_current     boolean      NOT NULL DEFAULT false,
    description    text,
    created_at     timestamptz  NOT NULL DEFAULT now(),
    updated_at     timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_educations_profile ON educations (profile_id);

CREATE TABLE experiences (
    id              uuid         PRIMARY KEY DEFAULT uuidv7(),
    profile_id      uuid         NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    company_name    varchar(255) NOT NULL,
    position        varchar(255) NOT NULL,
    employment_type varchar(20)  NOT NULL CHECK (employment_type IN ('internship', 'full_time', 'part_time', 'freelance')),
    start_date      date         NOT NULL,
    end_date        date,
    is_current      boolean      NOT NULL DEFAULT false,
    description     text,
    achievements    jsonb,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    updated_at      timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_experiences_profile ON experiences (profile_id);

CREATE TABLE skills (
    id         uuid         PRIMARY KEY DEFAULT uuidv7(),
    name       varchar(100) NOT NULL,
    category   varchar(20)  NOT NULL CHECK (category IN ('technical', 'soft', 'language', 'tool')),
    icon_url   varchar(500),
    created_at timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_skills_name ON skills (name);
CREATE INDEX idx_skills_name_trgm ON skills USING gin (lower(name) public.gin_trgm_ops);

CREATE TABLE user_skills (
    id                           uuid         PRIMARY KEY DEFAULT uuidv7(),
    profile_id                   uuid         NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    skill_id                     uuid         NOT NULL REFERENCES skills (id),
    level                        varchar(20)  NOT NULL CHECK (level IN ('beginner', 'intermediate', 'advanced', 'expert')),
    verified                     boolean      NOT NULL DEFAULT false,
    verified_at                  timestamptz,
    verification_reference_id    uuid,
    verification_score           smallint     CHECK (verification_score BETWEEN 0 AND 100),
    verification_idempotency_key varchar(255),
    created_at                   timestamptz  NOT NULL DEFAULT now(),
    updated_at                   timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_user_skills_profile_skill ON user_skills (profile_id, skill_id);
CREATE UNIQUE INDEX idx_user_skills_verification_key ON user_skills (verification_idempotency_key)
    WHERE verification_idempotency_key IS NOT NULL;

CREATE TABLE resumes (
    id                    uuid         PRIMARY KEY DEFAULT uuidv7(),
    profile_id            uuid         NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    file_url              varchar(500) NOT NULL,
    file_name             varchar(255) NOT NULL,
    file_type             varchar(10)  NOT NULL CHECK (file_type IN ('pdf', 'docx')),
    file_size_kb          int          NOT NULL CHECK (file_size_kb >= 0),
    checksum_sha256       char(64)     NOT NULL,
    parse_status          varchar(20)  NOT NULL DEFAULT 'pending' CHECK (parse_status IN ('pending', 'parsed', 'parse_failed')),
    parsed_data           jsonb,
    parse_error_code      varchar(80),
    last_parse_attempt_at timestamptz,
    is_primary            boolean      NOT NULL DEFAULT false,
    uploaded_at           timestamptz  NOT NULL DEFAULT now(),
    created_at            timestamptz  NOT NULL DEFAULT now(),
    updated_at            timestamptz  NOT NULL DEFAULT now(),
    deleted_at            timestamptz
);

CREATE INDEX idx_resumes_profile ON resumes (profile_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_resumes_profile_primary ON resumes (profile_id) WHERE is_primary AND deleted_at IS NULL;
CREATE INDEX idx_resumes_pending ON resumes (last_parse_attempt_at NULLS FIRST)
    WHERE parse_status = 'pending' AND deleted_at IS NULL;

CREATE TABLE portfolios (
    id          uuid         PRIMARY KEY DEFAULT uuidv7(),
    profile_id  uuid         NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    title       varchar(255) NOT NULL,
    url         varchar(500) NOT NULL,
    type        varchar(20)  NOT NULL CHECK (type IN ('github', 'behance', 'linkedin', 'website', 'other')),
    description text,
    created_at  timestamptz  NOT NULL DEFAULT now(),
    updated_at  timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_portfolios_profile ON portfolios (profile_id);

CREATE TABLE video_cvs (
    id               uuid         PRIMARY KEY DEFAULT uuidv7(),
    profile_id       uuid         NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    video_url        varchar(500) NOT NULL,
    thumbnail_url    varchar(500),
    duration_seconds int          CHECK (duration_seconds BETWEEN 1 AND 60),
    file_type        varchar(10)  NOT NULL CHECK (file_type IN ('mp4', 'webm')),
    uploaded_at      timestamptz  NOT NULL DEFAULT now(),
    created_at       timestamptz  NOT NULL DEFAULT now(),
    deleted_at       timestamptz
);

CREATE INDEX idx_video_cvs_profile ON video_cvs (profile_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE video_cvs;
DROP TABLE portfolios;
DROP TABLE resumes;
DROP TABLE user_skills;
DROP TABLE skills;
DROP TABLE experiences;
DROP TABLE educations;
DROP TABLE profiles;
