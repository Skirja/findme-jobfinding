-- Video CVs (ERD §5.9). Soft-deleted rows are invisible to every read.

-- name: ListVideoCvs :many
SELECT * FROM video_cvs WHERE profile_id = @profile_id AND deleted_at IS NULL ORDER BY uploaded_at DESC, id DESC;

-- name: InsertVideoCv :exec
INSERT INTO video_cvs (id, profile_id, video_url, duration_seconds, file_type, uploaded_at, created_at)
VALUES (@id, @profile_id, @video_url, @duration_seconds, @file_type, @uploaded_at, @uploaded_at);

-- name: SoftDeleteVideoCv :execrows
UPDATE video_cvs SET deleted_at = @deleted_at
WHERE id = @id AND profile_id = @profile_id AND deleted_at IS NULL;
