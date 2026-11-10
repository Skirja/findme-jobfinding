-- name: MarkUserErased :exec
INSERT INTO erased_users (user_id, erased_at) VALUES (@user_id, @erased_at)
ON CONFLICT (user_id) DO NOTHING;

-- name: IsUserErased :one
SELECT EXISTS (SELECT 1 FROM erased_users WHERE user_id = @user_id);

-- name: DeleteErasedUsersBefore :execrows
DELETE FROM erased_users WHERE erased_at < @before;
