-- Organization queries (ERD §6.1, slice S3). Soft-deleted organizations are
-- invisible to every read.

-- name: InsertOrganization :exec
INSERT INTO organizations (
    id, owner_user_id, type, name, slug, description, industry, website,
    location_city, location_province, employee_count, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12
);

-- name: SlugsWithPrefix :many
-- Slugs equal to the base or of the form base-<n>; slugs contain only
-- [a-z0-9-], so LIKE needs no escaping. Deleted organizations keep their
-- slug.
SELECT slug FROM organizations WHERE slug = sqlc.arg(base)::text OR slug LIKE sqlc.arg(base)::text || '-%';

-- name: OrganizationByID :one
SELECT id, owner_user_id, type, name, slug, logo_url, description, industry, website, location_city, location_province, employee_count, photos, benefits, culture, academic_metadata, verification_status, verification_note, verified_at, created_at, updated_at
FROM organizations WHERE id = $1 AND deleted_at IS NULL;

-- name: LockOrganization :one
SELECT id, owner_user_id, type, name, slug, logo_url, description, industry, website, location_city, location_province, employee_count, photos, benefits, culture, academic_metadata, verification_status, verification_note, verified_at, created_at, updated_at
FROM organizations WHERE id = $1 AND deleted_at IS NULL FOR UPDATE;

-- name: OrganizationBySlug :one
SELECT id, owner_user_id, type, name, slug, logo_url, description, industry, website, location_city, location_province, employee_count, photos, benefits, culture, academic_metadata, verification_status, verification_note, verified_at, created_at, updated_at
FROM organizations WHERE slug = $1 AND deleted_at IS NULL;

-- name: OrganizationsByIDs :many
SELECT id, owner_user_id, type, name, slug, logo_url, description, industry, website, location_city, location_province, employee_count, photos, benefits, culture, academic_metadata, verification_status, verification_note, verified_at, created_at, updated_at
FROM organizations WHERE id = ANY(sqlc.arg(ids)::uuid[]) AND deleted_at IS NULL ORDER BY id;

-- name: UpdateOrganization :exec
UPDATE organizations SET
    name = $2,
    logo_url = $3,
    description = $4,
    industry = $5,
    website = $6,
    location_city = $7,
    location_province = $8,
    employee_count = $9,
    photos = $10,
    benefits = $11,
    culture = $12,
    academic_metadata = $13,
    verification_status = $14,
    updated_at = $15
WHERE id = $1 AND deleted_at IS NULL;
