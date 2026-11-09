-- Resumes (ERD §5.7). Soft-deleted rows are invisible to every read.

-- name: ListResumes :many
SELECT * FROM resumes WHERE profile_id = @profile_id AND deleted_at IS NULL ORDER BY uploaded_at DESC, id DESC;

-- name: ResumeByID :one
SELECT * FROM resumes WHERE id = @id AND profile_id = @profile_id AND deleted_at IS NULL;

-- name: PrimaryResume :one
SELECT * FROM resumes WHERE profile_id = @profile_id AND is_primary AND deleted_at IS NULL;

-- name: InsertResume :exec
INSERT INTO resumes (id, profile_id, file_url, file_name, file_type, file_size_kb, checksum_sha256, is_primary, uploaded_at, created_at, updated_at)
VALUES (@id, @profile_id, @file_url, @file_name, @file_type, @file_size_kb, @checksum_sha256, @is_primary, @uploaded_at, @uploaded_at, @uploaded_at);

-- name: ClearPrimaryResume :exec
UPDATE resumes SET is_primary = false, updated_at = @updated_at
WHERE profile_id = @profile_id AND is_primary AND deleted_at IS NULL;

-- name: SetResumePrimary :exec
UPDATE resumes SET is_primary = true, updated_at = @updated_at
WHERE id = @id AND profile_id = @profile_id AND deleted_at IS NULL;

-- name: SoftDeleteResume :exec
UPDATE resumes SET deleted_at = @deleted_at, is_primary = false, updated_at = @deleted_at
WHERE id = @id AND profile_id = @profile_id;

-- name: NewestResume :one
SELECT * FROM resumes WHERE profile_id = @profile_id AND deleted_at IS NULL ORDER BY uploaded_at DESC, id DESC LIMIT 1;

-- name: ResetResumeParse :exec
UPDATE resumes SET parse_status = 'pending', parse_error_code = NULL, last_parse_attempt_at = NULL, updated_at = @updated_at
WHERE id = @id AND profile_id = @profile_id;

-- name: ClaimPendingResume :one
-- Leases the oldest pending resume to one worker: a crashed worker's lease
-- expires and the resume is picked up again.
UPDATE resumes SET last_parse_attempt_at = @now
WHERE id = (
    SELECT r.id FROM resumes r
    WHERE r.parse_status = 'pending' AND r.deleted_at IS NULL
      AND (r.last_parse_attempt_at IS NULL OR r.last_parse_attempt_at < @lease_before)
    ORDER BY r.last_parse_attempt_at NULLS FIRST, r.uploaded_at
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: ResumeForParseResult :one
SELECT * FROM resumes WHERE id = @id FOR UPDATE;

-- name: FinishResumeParse :exec
UPDATE resumes
SET parse_status = @parse_status, parsed_data = @parsed_data, parse_error_code = @parse_error_code, updated_at = @updated_at
WHERE id = @id;
