-- Skills master (ERD §5.4) and user skills (ERD §5.5).

-- name: SearchSkills :many
-- Exact and prefix matches first, then by trigram similarity; without q, by
-- name. @contains is the escaped "%q%" LIKE pattern (wildcards in q are
-- literal). The % operator and the LIKE both use idx_skills_name_trgm.
SELECT s.*, count(*) OVER () AS total
FROM skills s
WHERE (sqlc.narg(category)::text IS NULL OR s.category = sqlc.narg(category))
  AND (sqlc.narg(q)::text IS NULL
       OR lower(s.name) LIKE sqlc.narg(contains)::text ESCAPE '\'
       OR lower(s.name) OPERATOR(public.%) lower(sqlc.narg(q)))
ORDER BY
    CASE WHEN sqlc.narg(q)::text IS NOT NULL AND lower(s.name) = lower(sqlc.narg(q)) THEN 0
         WHEN sqlc.narg(q)::text IS NOT NULL AND starts_with(lower(s.name), lower(sqlc.narg(q))) THEN 1
         ELSE 2 END,
    CASE WHEN sqlc.narg(q)::text IS NULL THEN 0
         ELSE public.similarity(lower(s.name), lower(sqlc.narg(q))) END DESC,
    s.name
LIMIT @lim OFFSET @off;

-- name: SkillByID :one
SELECT * FROM skills WHERE id = @id;

-- name: SkillsByIDs :many
-- Master skills by id for Job (GetSkills, S6); unknown ids are absent.
SELECT * FROM skills WHERE id = ANY(@ids::uuid[]) ORDER BY name;

-- name: SkillsByLowerNames :many
SELECT * FROM skills WHERE lower(name) = ANY(@names::text[]);

-- name: ListUserSkills :many
SELECT us.*, s.name, s.category
FROM user_skills us
JOIN skills s ON s.id = us.skill_id
WHERE us.profile_id = @profile_id
ORDER BY s.name;

-- name: UserSkillByID :one
SELECT us.*, s.name, s.category
FROM user_skills us
JOIN skills s ON s.id = us.skill_id
WHERE us.id = @id AND us.profile_id = @profile_id;

-- name: InsertUserSkill :exec
INSERT INTO user_skills (id, profile_id, skill_id, level, created_at, updated_at)
VALUES (@id, @profile_id, @skill_id, @level, @created_at, @created_at);

-- name: InsertUserSkillIfAbsent :execrows
INSERT INTO user_skills (id, profile_id, skill_id, level, created_at, updated_at)
VALUES (@id, @profile_id, @skill_id, @level, @created_at, @created_at)
ON CONFLICT (profile_id, skill_id) DO NOTHING;

-- name: UpdateUserSkillLevel :exec
UPDATE user_skills SET level = @level, updated_at = @updated_at WHERE id = @id AND profile_id = @profile_id;

-- name: DeleteUserSkill :execrows
DELETE FROM user_skills WHERE id = @id AND profile_id = @profile_id;

-- name: SkillSet :many
SELECT skill_id, verified FROM user_skills WHERE profile_id = @profile_id ORDER BY skill_id;
