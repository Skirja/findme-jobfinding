-- Educations (ERD §5.2). Every query is scoped to the owning profile.

-- name: ListEducations :many
SELECT * FROM educations WHERE profile_id = @profile_id ORDER BY start_date DESC, id DESC;

-- name: EducationByID :one
SELECT * FROM educations WHERE id = @id AND profile_id = @profile_id;

-- name: InsertEducation :exec
INSERT INTO educations (id, profile_id, institution, degree, field_of_study, gpa, start_date, end_date, is_current, description, created_at, updated_at)
VALUES (@id, @profile_id, @institution, @degree, @field_of_study, @gpa, @start_date, @end_date, @is_current, @description, @created_at, @created_at);

-- name: UpdateEducation :exec
UPDATE educations
SET institution = @institution, degree = @degree, field_of_study = @field_of_study, gpa = @gpa,
    start_date = @start_date, end_date = @end_date, is_current = @is_current, description = @description,
    updated_at = @updated_at
WHERE id = @id AND profile_id = @profile_id;

-- name: DeleteEducation :execrows
DELETE FROM educations WHERE id = @id AND profile_id = @profile_id;

-- name: EducationExists :one
SELECT EXISTS (
    SELECT 1 FROM educations
    WHERE profile_id = @profile_id AND lower(institution) = lower(@institution) AND start_date = @start_date
);
