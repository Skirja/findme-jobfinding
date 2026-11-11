-- Career paths (ERD §9.2, FR-625).

-- name: InsertCareerPath :exec
INSERT INTO career_paths (
    id, user_id, target_role, current_skills, gap_skills, suggested_path, resources, language,
    ai_raw_response, generated_at
) VALUES (
    @id, @user_id, @target_role, @current_skills, @gap_skills, @suggested_path, @resources, @language,
    @ai_raw_response, @generated_at
);

-- name: ListCareerPaths :many
SELECT id, user_id, target_role, current_skills, gap_skills, suggested_path, resources, language, generated_at
FROM career_paths
WHERE user_id = @user_id
ORDER BY generated_at DESC, id DESC
LIMIT @lim OFFSET @off;

-- name: CountCareerPaths :one
SELECT count(*) FROM career_paths WHERE user_id = @user_id;

-- name: GetCareerPath :one
SELECT id, user_id, target_role, current_skills, gap_skills, suggested_path, resources, language, generated_at
FROM career_paths
WHERE id = @id AND user_id = @user_id;

-- name: DeleteUserCareerPaths :exec
DELETE FROM career_paths WHERE user_id = @user_id;

-- name: PurgeCareerRawResponses :execrows
UPDATE career_paths SET ai_raw_response = NULL
WHERE ai_raw_response IS NOT NULL AND generated_at < @before;
