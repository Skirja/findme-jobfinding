-- name: InsertNotification :exec
INSERT INTO notifications (id, user_id, type, title, body, data, channel, sent_at, created_at)
VALUES (@id, @user_id, @type, @title, @body, @data, @channel, @sent_at, @created_at);

-- name: ListNotifications :many
SELECT * FROM notifications
WHERE user_id = @user_id
  AND (sqlc.narg(is_read)::boolean IS NULL OR is_read = sqlc.narg(is_read)::boolean)
  AND (sqlc.narg(type)::varchar IS NULL OR type = sqlc.narg(type)::varchar)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(lim)::bigint OFFSET sqlc.arg(off)::bigint;

-- name: MarkNotificationRead :one
UPDATE notifications
SET is_read = true, read_at = COALESCE(read_at, @at)
WHERE id = @id AND user_id = @user_id
RETURNING *;

-- name: MarkAllNotificationsRead :execrows
UPDATE notifications SET is_read = true, read_at = @at
WHERE user_id = @user_id AND NOT is_read;

-- name: DeleteNotification :execrows
DELETE FROM notifications WHERE id = @id AND user_id = @user_id;

-- name: DeleteUserNotifications :exec
DELETE FROM notifications WHERE user_id = @user_id;

-- name: DeleteNotificationsBefore :execrows
DELETE FROM notifications WHERE created_at < @before;

-- name: CountNotificationTotals :one
-- The filtered total and the unread count of a user in one snapshot.
SELECT
    count(*) FILTER (WHERE (sqlc.narg(is_read)::boolean IS NULL OR is_read = sqlc.narg(is_read)::boolean)
                       AND (sqlc.narg(type)::varchar IS NULL OR type = sqlc.narg(type)::varchar)) AS total,
    count(*) FILTER (WHERE NOT is_read) AS unread
FROM notifications
WHERE user_id = @user_id;
