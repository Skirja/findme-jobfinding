-- Job categories and jobs (ERD §6.3, §6.4, §14.3; slice S6).
--
-- The category tree is master data, so it ships with the migration (every
-- environment needs it); names are unique across the tree (ERD §6.3).
-- required_skills / nice_to_have_skills hold arrays of user_profile.skills
-- ids (logical references, no cross-schema foreign key, ADR-0008).
-- idx_jobs_org_status supports the my-jobs list (FR-306) and the plan
-- change that unfeatures an organization's listings (FR-514).
-- search_vector follows ADR-0014: A title, B skills/keywords, C description.
-- Skills are ids of another schema, so the requirements text (where postings
-- list skills and keywords) carries weight B.

-- +goose Up
CREATE TABLE job_categories (
    id         uuid         PRIMARY KEY DEFAULT uuidv7(),
    name       varchar(100) NOT NULL,
    slug       varchar(100) NOT NULL,
    parent_id  uuid         REFERENCES job_categories (id),
    created_at timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_job_categories_name ON job_categories (name);
CREATE UNIQUE INDEX idx_job_categories_slug ON job_categories (slug);
CREATE INDEX idx_job_categories_parent ON job_categories (parent_id) WHERE parent_id IS NOT NULL;

CREATE TABLE jobs (
    id                       uuid         PRIMARY KEY DEFAULT uuidv7(),
    organization_id          uuid         NOT NULL REFERENCES organizations (id),
    category_id              uuid         REFERENCES job_categories (id),
    title                    varchar(255) NOT NULL,
    slug                     varchar(255) NOT NULL,
    description              text         NOT NULL,
    requirements             text,
    employment_type          varchar(20)  NOT NULL
                             CHECK (employment_type IN ('full_time', 'part_time', 'contract', 'freelance', 'internship')),
    experience_level         varchar(20)  NOT NULL CHECK (experience_level IN ('internship', 'entry_level')),
    location_city            varchar(100),
    location_province        varchar(100),
    is_remote                boolean      NOT NULL DEFAULT false,
    salary_min               bigint       CHECK (salary_min >= 0),
    salary_max               bigint       CHECK (salary_max >= 0),
    currency                 char(3)      NOT NULL DEFAULT 'IDR',
    duration_months          int,
    start_date               date,
    application_deadline     date,
    experience_years_min     int          NOT NULL DEFAULT 0,
    required_skills          jsonb,
    nice_to_have_skills      jsonb,
    is_featured              boolean      NOT NULL DEFAULT false,
    is_sponsored             boolean      NOT NULL DEFAULT false,
    status                   varchar(20)  NOT NULL DEFAULT 'draft'
                             CHECK (status IN ('draft', 'active', 'closed', 'expired')),
    moderation_status        varchar(20)  NOT NULL DEFAULT 'pending'
                             CHECK (moderation_status IN ('pending', 'approved', 'flagged', 'rejected')),
    visibility               varchar(20)  NOT NULL DEFAULT 'public' CHECK (visibility IN ('public', 'campus_only')),
    audience_organization_id uuid         REFERENCES organizations (id),
    view_count               int          NOT NULL DEFAULT 0,
    application_count        int          NOT NULL DEFAULT 0,
    search_vector            tsvector GENERATED ALWAYS AS (
                                 setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
                                 setweight(to_tsvector('simple', coalesce(requirements, '')), 'B') ||
                                 setweight(to_tsvector('simple', coalesce(description, '')), 'C')
                             ) STORED,
    posted_at                timestamptz,
    closed_at                timestamptz,
    created_at               timestamptz  NOT NULL DEFAULT now(),
    updated_at               timestamptz  NOT NULL DEFAULT now(),
    deleted_at               timestamptz,
    CONSTRAINT chk_jobs_audience CHECK (
        (visibility = 'public'      AND audience_organization_id IS NULL) OR
        (visibility = 'campus_only' AND audience_organization_id IS NOT NULL)
    ),
    CONSTRAINT chk_jobs_salary_range CHECK (
        salary_min IS NULL OR salary_max IS NULL OR salary_min <= salary_max
    )
);

CREATE UNIQUE INDEX idx_jobs_slug ON jobs (slug);
CREATE INDEX idx_jobs_slug_pattern ON jobs (slug varchar_pattern_ops);
CREATE INDEX idx_jobs_status_posted ON jobs (status, posted_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_jobs_organization ON jobs (organization_id);
CREATE INDEX idx_jobs_org_status ON jobs (organization_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_jobs_type_location ON jobs (employment_type, experience_level, location_province) WHERE deleted_at IS NULL;
CREATE INDEX idx_jobs_audience ON jobs (audience_organization_id) WHERE audience_organization_id IS NOT NULL;
CREATE INDEX idx_jobs_category ON jobs (category_id) WHERE category_id IS NOT NULL;
CREATE INDEX idx_jobs_search ON jobs USING gin (search_vector);
CREATE INDEX idx_jobs_title_trgm ON jobs USING gin (title public.gin_trgm_ops);

INSERT INTO job_categories (id, name, slug, parent_id) VALUES
    ('01990000-0000-7000-8000-000000000601', 'Technology', 'technology', NULL),
    ('01990000-0000-7000-8000-000000000602', 'Design', 'design', NULL),
    ('01990000-0000-7000-8000-000000000603', 'Business', 'business', NULL),
    ('01990000-0000-7000-8000-000000000604', 'Engineering', 'engineering', NULL),
    ('01990000-0000-7000-8000-000000000605', 'Media and Communication', 'media-communication', NULL),
    ('01990000-0000-7000-8000-000000000606', 'Education', 'education', NULL),
    ('01990000-0000-7000-8000-000000000607', 'Health', 'health', NULL),
    ('01990000-0000-7000-8000-000000000608', 'Hospitality and Tourism', 'hospitality-tourism', NULL),
    ('01990000-0000-7000-8000-000000000611', 'Frontend', 'frontend', '01990000-0000-7000-8000-000000000601'),
    ('01990000-0000-7000-8000-000000000612', 'Backend', 'backend', '01990000-0000-7000-8000-000000000601'),
    ('01990000-0000-7000-8000-000000000613', 'Mobile', 'mobile', '01990000-0000-7000-8000-000000000601'),
    ('01990000-0000-7000-8000-000000000614', 'Data and AI', 'data-ai', '01990000-0000-7000-8000-000000000601'),
    ('01990000-0000-7000-8000-000000000615', 'DevOps and Cloud', 'devops-cloud', '01990000-0000-7000-8000-000000000601'),
    ('01990000-0000-7000-8000-000000000616', 'Quality Assurance', 'quality-assurance', '01990000-0000-7000-8000-000000000601'),
    ('01990000-0000-7000-8000-000000000617', 'Cybersecurity', 'cybersecurity', '01990000-0000-7000-8000-000000000601'),
    ('01990000-0000-7000-8000-000000000621', 'UI/UX Design', 'ui-ux-design', '01990000-0000-7000-8000-000000000602'),
    ('01990000-0000-7000-8000-000000000622', 'Graphic Design', 'graphic-design', '01990000-0000-7000-8000-000000000602'),
    ('01990000-0000-7000-8000-000000000623', 'Product Design', 'product-design', '01990000-0000-7000-8000-000000000602'),
    ('01990000-0000-7000-8000-000000000631', 'Marketing', 'marketing', '01990000-0000-7000-8000-000000000603'),
    ('01990000-0000-7000-8000-000000000632', 'Sales', 'sales', '01990000-0000-7000-8000-000000000603'),
    ('01990000-0000-7000-8000-000000000633', 'Finance and Accounting', 'finance-accounting', '01990000-0000-7000-8000-000000000603'),
    ('01990000-0000-7000-8000-000000000634', 'Human Resources', 'human-resources', '01990000-0000-7000-8000-000000000603'),
    ('01990000-0000-7000-8000-000000000635', 'Operations', 'operations', '01990000-0000-7000-8000-000000000603'),
    ('01990000-0000-7000-8000-000000000636', 'Product Management', 'product-management', '01990000-0000-7000-8000-000000000603'),
    ('01990000-0000-7000-8000-000000000641', 'Civil Engineering', 'civil-engineering', '01990000-0000-7000-8000-000000000604'),
    ('01990000-0000-7000-8000-000000000642', 'Mechanical Engineering', 'mechanical-engineering', '01990000-0000-7000-8000-000000000604'),
    ('01990000-0000-7000-8000-000000000643', 'Electrical Engineering', 'electrical-engineering', '01990000-0000-7000-8000-000000000604'),
    ('01990000-0000-7000-8000-000000000651', 'Content Writing', 'content-writing', '01990000-0000-7000-8000-000000000605'),
    ('01990000-0000-7000-8000-000000000652', 'Social Media', 'social-media', '01990000-0000-7000-8000-000000000605'),
    ('01990000-0000-7000-8000-000000000653', 'Public Relations', 'public-relations', '01990000-0000-7000-8000-000000000605'),
    ('01990000-0000-7000-8000-000000000661', 'Teaching', 'teaching', '01990000-0000-7000-8000-000000000606'),
    ('01990000-0000-7000-8000-000000000671', 'Healthcare', 'healthcare', '01990000-0000-7000-8000-000000000607'),
    ('01990000-0000-7000-8000-000000000681', 'Hospitality', 'hospitality', '01990000-0000-7000-8000-000000000608');

-- +goose Down
DROP TABLE jobs;
DROP TABLE job_categories;
