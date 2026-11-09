-- Organizations, members and invitations (ERD §6.1–6.3; slice S3). Every
-- *_url column holds a Garage object key, never a presigned URL (ERD §1.10).
--
-- Additions to ERD §6 made in S3 (recorded in the ERD):
--   organizations.academic_metadata  campus academic metadata (FR-224);
--   organizations.photos             array of {id, key} objects, so a photo
--                                    can be deleted by ID;
--   organization_members UNIQUE (user_id): a user belongs to at most one
--                                    organization;
--   organization_invitations         emailed single-use invitations (FR-226).

-- +goose Up
CREATE TABLE organizations (
    id                  uuid         PRIMARY KEY DEFAULT uuidv7(),
    owner_user_id       uuid         NOT NULL,
    type                varchar(20)  NOT NULL CHECK (type IN ('company', 'campus')),
    name                varchar(255) NOT NULL,
    slug                varchar(255) NOT NULL,
    logo_url            varchar(500),
    description         text,
    industry            varchar(100),
    website             varchar(500),
    location_city       varchar(100),
    location_province   varchar(100),
    employee_count      int          CHECK (employee_count IS NULL OR employee_count >= 1),
    photos              jsonb        NOT NULL DEFAULT '[]'::jsonb,
    benefits            jsonb        NOT NULL DEFAULT '[]'::jsonb,
    culture             jsonb,
    academic_metadata   jsonb,
    verification_status varchar(20)  NOT NULL DEFAULT 'unverified'
                        CHECK (verification_status IN ('unverified', 'pending', 'verified', 'rejected')),
    verification_note   text,
    verified_at         timestamptz,
    search_vector       tsvector GENERATED ALWAYS AS (
                            setweight(to_tsvector('simple', coalesce(name, '')), 'A') ||
                            setweight(to_tsvector('simple', coalesce(description, '')), 'B')
                        ) STORED,
    created_at          timestamptz  NOT NULL DEFAULT now(),
    updated_at          timestamptz  NOT NULL DEFAULT now(),
    deleted_at          timestamptz,
    -- Company-only fields stay empty on campus organizations (FR-221, FR-224).
    CONSTRAINT organizations_campus_fields CHECK (
        type = 'company'
        OR (industry IS NULL AND employee_count IS NULL AND culture IS NULL AND benefits = '[]'::jsonb)
    ),
    CONSTRAINT organizations_company_fields CHECK (type = 'campus' OR academic_metadata IS NULL)
);

CREATE UNIQUE INDEX idx_organizations_slug ON organizations (slug);
-- Prefix search of slug variants (base-<n>) on create.
CREATE INDEX idx_organizations_slug_pattern ON organizations (slug text_pattern_ops);
CREATE INDEX idx_organizations_owner ON organizations (owner_user_id);
CREATE INDEX idx_organizations_type_verification ON organizations (type, verification_status) WHERE deleted_at IS NULL;
CREATE INDEX idx_organizations_search ON organizations USING gin (search_vector);
CREATE INDEX idx_organizations_name_trgm ON organizations USING gin (name public.gin_trgm_ops);

CREATE TABLE organization_members (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    user_id         uuid        NOT NULL,
    role            varchar(20) NOT NULL CHECK (role IN ('owner', 'hr', 'recruiter', 'campus_admin', 'staff')),
    invited_at      timestamptz,
    joined_at       timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_organization_members_organization_user ON organization_members (organization_id, user_id);
CREATE UNIQUE INDEX idx_organization_members_user ON organization_members (user_id);
CREATE UNIQUE INDEX idx_organization_members_owner ON organization_members (organization_id) WHERE role = 'owner';

CREATE TABLE organization_invitations (
    id              uuid         PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid         NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    email           varchar(255) NOT NULL CHECK (email = lower(email)),
    role            varchar(20)  NOT NULL CHECK (role IN ('hr', 'recruiter', 'campus_admin', 'staff')),
    token_hash      char(64)     NOT NULL,
    invited_by      uuid         NOT NULL,
    expires_at      timestamptz  NOT NULL,
    accepted_at     timestamptz,
    accepted_by     uuid,
    revoked_at      timestamptz,
    created_at      timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_organization_invitations_token ON organization_invitations (token_hash);
CREATE UNIQUE INDEX idx_organization_invitations_open ON organization_invitations (organization_id, email)
    WHERE accepted_at IS NULL AND revoked_at IS NULL;
CREATE INDEX idx_organization_invitations_accepted ON organization_invitations (organization_id, accepted_by)
    WHERE accepted_by IS NOT NULL;

-- +goose Down
DROP TABLE organization_invitations;
DROP TABLE organization_members;
DROP TABLE organizations;
