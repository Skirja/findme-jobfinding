-- Experiences (ERD §5.3). Every query is scoped to the owning profile.

-- name: ListExperiences :many
SELECT * FROM experiences WHERE profile_id = @profile_id ORDER BY start_date DESC, id DESC;

-- name: ExperienceByID :one
SELECT * FROM experiences WHERE id = @id AND profile_id = @profile_id;

-- name: InsertExperience :exec
INSERT INTO experiences (id, profile_id, company_name, position, employment_type, start_date, end_date, is_current, description, achievements, created_at, updated_at)
VALUES (@id, @profile_id, @company_name, @position, @employment_type, @start_date, @end_date, @is_current, @description, @achievements, @created_at, @created_at);

-- name: UpdateExperience :exec
UPDATE experiences
SET company_name = @company_name, position = @position, employment_type = @employment_type,
    start_date = @start_date, end_date = @end_date, is_current = @is_current, description = @description,
    achievements = @achievements, updated_at = @updated_at
WHERE id = @id AND profile_id = @profile_id;

-- name: DeleteExperience :execrows
DELETE FROM experiences WHERE id = @id AND profile_id = @profile_id;

-- name: ExperienceExists :one
SELECT EXISTS (
    SELECT 1 FROM experiences
    WHERE profile_id = @profile_id AND lower(company_name) = lower(@company_name)
      AND lower(position) = lower(@position) AND start_date = @start_date
);
