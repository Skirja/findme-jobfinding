-- name: GetPreferences :one
SELECT * FROM notification_preferences WHERE user_id = @user_id;

-- name: PatchPreferences :one
-- A missing row means every toggle is true (ERD §11.3); fields left NULL
-- keep their value.
INSERT INTO notification_preferences AS p (user_id, email_notifications, application_status, job_alerts, messages, system, updated_at)
VALUES (
    @user_id,
    COALESCE(sqlc.narg(email_notifications)::boolean, true),
    COALESCE(sqlc.narg(application_status)::boolean, true),
    COALESCE(sqlc.narg(job_alerts)::boolean, true),
    COALESCE(sqlc.narg(messages)::boolean, true),
    COALESCE(sqlc.narg(system)::boolean, true),
    @updated_at
)
ON CONFLICT (user_id) DO UPDATE SET
    email_notifications = COALESCE(sqlc.narg(email_notifications)::boolean, p.email_notifications),
    application_status  = COALESCE(sqlc.narg(application_status)::boolean, p.application_status),
    job_alerts          = COALESCE(sqlc.narg(job_alerts)::boolean, p.job_alerts),
    messages            = COALESCE(sqlc.narg(messages)::boolean, p.messages),
    system              = COALESCE(sqlc.narg(system)::boolean, p.system),
    updated_at          = @updated_at
RETURNING *;

-- name: DeletePreferences :exec
DELETE FROM notification_preferences WHERE user_id = @user_id;
