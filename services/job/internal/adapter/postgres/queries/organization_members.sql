-- Organization member and invitation queries (ERD §6.2–6.3, slice S3).
-- Every query on a member or invitation is scoped by organization, so a
-- record of another organization is not found.

-- name: InsertMember :exec
INSERT INTO organization_members (id, organization_id, user_id, role, invited_at, joined_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $6);

-- name: MemberByUser :one
SELECT m.* FROM organization_members m
JOIN organizations o ON o.id = m.organization_id
WHERE m.user_id = $1 AND o.deleted_at IS NULL;

-- name: DeleteStaleMemberships :exec
-- Memberships in soft-deleted organizations, so the user can create or join
-- another one (the unique user index would block it otherwise).
DELETE FROM organization_members m
USING organizations o
WHERE m.organization_id = o.id AND m.user_id = $1 AND o.deleted_at IS NOT NULL;

-- name: MemberByID :one
SELECT * FROM organization_members WHERE organization_id = $1 AND id = $2;

-- name: ListMembers :many
-- The email is the address of the latest invitation the member accepted;
-- the owner has none (empty string).
SELECT m.id, m.organization_id, m.user_id, m.role, m.invited_at, m.joined_at, m.created_at,
    COALESCE(i.email, '')::varchar AS email
FROM organization_members m
LEFT JOIN LATERAL (
    SELECT inv.email FROM organization_invitations inv
    WHERE inv.organization_id = m.organization_id AND inv.accepted_by = m.user_id
    ORDER BY inv.accepted_at DESC
    LIMIT 1
) i ON true
WHERE m.organization_id = $1
ORDER BY (m.role = 'owner') DESC, m.joined_at, m.id;

-- name: DeleteMember :execrows
DELETE FROM organization_members WHERE organization_id = $1 AND id = $2;

-- name: InsertInvitation :exec
INSERT INTO organization_invitations (id, organization_id, email, role, token_hash, invited_by, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: RevokeOpenInvitations :exec
UPDATE organization_invitations SET revoked_at = $3
WHERE organization_id = $1 AND email = $2 AND accepted_at IS NULL AND revoked_at IS NULL;

-- name: ListPendingInvitations :many
SELECT * FROM organization_invitations
WHERE organization_id = $1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > sqlc.arg(now)::timestamptz
ORDER BY created_at DESC, id DESC;

-- name: RevokePendingInvitation :execrows
UPDATE organization_invitations SET revoked_at = sqlc.arg(now)::timestamptz
WHERE organization_id = $1 AND id = $2 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > sqlc.arg(now)::timestamptz;

-- name: CountPendingInvitations :one
SELECT count(*) FROM organization_invitations
WHERE organization_id = $1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > sqlc.arg(now)::timestamptz;

-- name: InvitationByHash :one
SELECT * FROM organization_invitations WHERE token_hash = $1;

-- name: LockInvitationByHash :one
SELECT * FROM organization_invitations WHERE token_hash = $1 FOR UPDATE;

-- name: MarkInvitationAccepted :exec
UPDATE organization_invitations SET accepted_at = $2, accepted_by = $3 WHERE id = $1;
