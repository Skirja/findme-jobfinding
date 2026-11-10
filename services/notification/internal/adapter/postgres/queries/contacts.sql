-- name: UpsertContact :exec
INSERT INTO recipient_contacts (user_id, email, source_event_id, updated_at)
VALUES (@user_id, @email, @source_event_id, @updated_at)
ON CONFLICT (user_id) DO UPDATE SET
    email = EXCLUDED.email,
    source_event_id = EXCLUDED.source_event_id,
    updated_at = EXCLUDED.updated_at;

-- name: GetContactEmail :one
SELECT email FROM recipient_contacts WHERE user_id = @user_id;

-- name: DeleteContact :exec
DELETE FROM recipient_contacts WHERE user_id = @user_id;
