-- Profiles (ERD §5.1).

-- name: InsertProfile :execrows
INSERT INTO profiles (id, user_id, role, full_name, created_at, updated_at)
VALUES (@id, @user_id, @role, @full_name, @created_at, @created_at)
ON CONFLICT (user_id) DO NOTHING;

-- name: ProfileByUserID :one
SELECT * FROM profiles WHERE user_id = @user_id AND deleted_at IS NULL;

-- name: ProfileByUserIDForUpdate :one
SELECT * FROM profiles WHERE user_id = @user_id AND deleted_at IS NULL FOR UPDATE;

-- name: ProfileByIDForUpdate :one
SELECT * FROM profiles WHERE id = @id AND deleted_at IS NULL FOR UPDATE;

-- name: UpdateProfileFields :exec
UPDATE profiles
SET full_name = @full_name,
    phone = @phone,
    bio = @bio,
    location_city = @location_city,
    location_province = @location_province,
    headline = @headline,
    language = @language,
    social_links = @social_links,
    preferences = @preferences,
    updated_at = @updated_at
WHERE id = @id;

-- name: SetProfileAvatar :exec
UPDATE profiles SET avatar_url = @avatar_url, updated_at = @updated_at WHERE id = @id;

-- name: SetProfileCompleteness :exec
UPDATE profiles SET profile_completeness = @profile_completeness WHERE id = @id;

-- name: BumpProfileVersion :one
UPDATE profiles SET profile_version = profile_version + 1, updated_at = @updated_at
WHERE id = @id
RETURNING profile_version;

-- name: TouchProfile :exec
UPDATE profiles SET updated_at = @updated_at WHERE id = @id;

-- name: ProfileCounts :one
SELECT
    (SELECT count(*) FROM educations e WHERE e.profile_id = @profile_id)::int AS educations,
    (SELECT count(*) FROM experiences x WHERE x.profile_id = @profile_id)::int AS experiences,
    (SELECT count(*) FROM user_skills s WHERE s.profile_id = @profile_id)::int AS skills,
    (SELECT count(*) FROM resumes r WHERE r.profile_id = @profile_id AND r.deleted_at IS NULL)::int AS resumes,
    (SELECT count(*) FROM portfolios p WHERE p.profile_id = @profile_id)::int AS portfolios,
    (SELECT count(*) FROM video_cvs v WHERE v.profile_id = @profile_id AND v.deleted_at IS NULL)::int AS video_cvs;

-- name: UserSummaries :many
-- Display data of live profiles for Chat (GetUserSummaries, S11).
SELECT user_id, role, full_name, avatar_url FROM profiles
WHERE user_id = ANY(@user_ids::uuid[]) AND deleted_at IS NULL;
