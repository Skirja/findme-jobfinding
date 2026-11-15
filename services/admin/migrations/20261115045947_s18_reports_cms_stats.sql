-- S18 (ADR-0030): user reports (ERD §10.1), CMS content (§10.3), daily
-- platform statistics (§10.4) and the report actions of the moderation log
-- (§10.2).

-- +goose Up
CREATE TABLE reports (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    reporter_id     uuid        NOT NULL,
    target_type     varchar(20) NOT NULL
        CONSTRAINT chk_reports_target_type
        CHECK (target_type IN ('user', 'organization', 'job', 'message', 'company_review')),
    target_id       uuid        NOT NULL,
    reason          varchar(20) NOT NULL
        CONSTRAINT chk_reports_reason
        CHECK (reason IN ('spam', 'inappropriate', 'fraud', 'other')),
    description     text,
    status          varchar(20) NOT NULL DEFAULT 'pending'
        CONSTRAINT chk_reports_status
        CHECK (status IN ('pending', 'reviewed', 'resolved', 'dismissed')),
    resolved_by     uuid,
    resolution_note text,
    resolved_at     timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_reports_status_created ON reports (status, created_at DESC);
CREATE INDEX idx_reports_target ON reports (target_type, target_id);
CREATE UNIQUE INDEX uq_reports_open_per_reporter ON reports (reporter_id, target_type, target_id)
    WHERE status IN ('pending', 'reviewed');

COMMENT ON TABLE reports IS 'User reports of users, organizations, jobs, messages and company reviews (ERD 10.1).';
COMMENT ON COLUMN reports.reporter_id IS 'Logical ref to auth.users.id; no cross-schema FK.';
COMMENT ON COLUMN reports.target_id IS 'Polymorphic logical ref by target_type; not checked by Admin.';
COMMENT ON COLUMN reports.resolved_by IS 'Logical ref to auth.users.id: the admin of the last decision.';
COMMENT ON COLUMN reports.resolution_note IS 'Note of the last decision; null when none.';
COMMENT ON COLUMN reports.resolved_at IS 'Set when the report is dismissed or resolved.';

CREATE TABLE cms_content (
    id           uuid         PRIMARY KEY DEFAULT uuidv7(),
    slug         varchar(255) NOT NULL,
    title        varchar(255) NOT NULL,
    body         text         NOT NULL,
    type         varchar(20)  NOT NULL
        CONSTRAINT chk_cms_content_type
        CHECK (type IN ('page', 'blog', 'faq', 'terms', 'privacy')),
    status       varchar(20)  NOT NULL DEFAULT 'draft'
        CONSTRAINT chk_cms_content_status
        CHECK (status IN ('draft', 'published', 'archived')),
    parent_id    uuid
        CONSTRAINT fk_cms_content_parent REFERENCES cms_content (id),
    metadata     jsonb,
    author_id    uuid         NOT NULL,
    published_at timestamptz,
    created_at   timestamptz  NOT NULL DEFAULT now(),
    updated_at   timestamptz  NOT NULL DEFAULT now(),
    deleted_at   timestamptz
);

CREATE UNIQUE INDEX idx_cms_content_slug ON cms_content (slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_cms_content_type_status ON cms_content (type, status, published_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_cms_content_parent ON cms_content (parent_id) WHERE parent_id IS NOT NULL;

COMMENT ON TABLE cms_content IS 'Pages, blog articles, FAQs, terms and privacy policy in markdown (ERD 10.3).';
COMMENT ON COLUMN cms_content.author_id IS 'Logical ref to auth.users.id (the creating admin); no cross-schema FK.';
COMMENT ON COLUMN cms_content.metadata IS 'seo_title, seo_description, og_image.';
COMMENT ON COLUMN cms_content.published_at IS 'First time the row became published; kept afterwards.';

CREATE TABLE platform_stats (
    id                  uuid        PRIMARY KEY DEFAULT uuidv7(),
    stat_date           date        NOT NULL CONSTRAINT uq_platform_stats_date UNIQUE,
    total_users         int         NOT NULL DEFAULT 0,
    total_seekers       int         NOT NULL DEFAULT 0,
    total_employers     int         NOT NULL DEFAULT 0,
    total_organizations int         NOT NULL DEFAULT 0,
    total_jobs          int         NOT NULL DEFAULT 0,
    total_active_jobs   int         NOT NULL DEFAULT 0,
    total_applications  int         NOT NULL DEFAULT 0,
    revenue_idr         bigint      NOT NULL DEFAULT 0,
    extra_stats         jsonb,
    created_at          timestamptz NOT NULL DEFAULT now()
);

COMMENT ON TABLE platform_stats IS 'One row per UTC day, filled by the Admin stats aggregator (ERD 10.4).';
COMMENT ON COLUMN platform_stats.revenue_idr IS 'IDR of the invoices paid on stat_date.';
COMMENT ON COLUMN platform_stats.extra_stats IS 'The day''s counts of the GetDailyStats RPCs (ADR-0030 4).';

ALTER TABLE moderation_logs DROP CONSTRAINT chk_moderation_logs_action;
ALTER TABLE moderation_logs ADD CONSTRAINT chk_moderation_logs_action
    CHECK (action IN ('approve', 'reject', 'suspend', 'ban', 'verify', 'delete', 'restore', 'flag',
                      'review', 'dismiss', 'resolve'));

-- +goose Down
-- The log is append-only: rows of the S18 actions stay, so the S17 check is
-- restored NOT VALID (it applies to new rows only).
ALTER TABLE moderation_logs DROP CONSTRAINT chk_moderation_logs_action;
ALTER TABLE moderation_logs ADD CONSTRAINT chk_moderation_logs_action
    CHECK (action IN ('approve', 'reject', 'suspend', 'ban', 'verify', 'delete', 'restore', 'flag')) NOT VALID;
DROP TABLE platform_stats;
DROP TABLE cms_content;
DROP TABLE reports;
