-- Conversations, messages and presence (ERD §7, ADR-0023).

-- name: FindConversation :one
SELECT * FROM conversations
WHERE seeker_id = @seeker_id AND employer_id = @employer_id
  AND job_id IS NOT DISTINCT FROM sqlc.narg('job_id')::uuid;

-- name: InsertConversation :one
INSERT INTO conversations (seeker_id, employer_id, organization_id, job_id, created_at, updated_at)
VALUES (@seeker_id, @employer_id, sqlc.narg('organization_id')::uuid, sqlc.narg('job_id')::uuid, @now, @now)
ON CONFLICT (seeker_id, employer_id, job_id) DO NOTHING
RETURNING *;

-- name: GetConversation :one
SELECT * FROM conversations WHERE id = @id;

-- name: LockConversation :one
SELECT * FROM conversations WHERE id = @id FOR UPDATE;

-- name: SetConversationStatus :one
UPDATE conversations SET status = @status, updated_at = @now
WHERE id = @id
RETURNING *;

-- name: InsertMessage :one
INSERT INTO messages (conversation_id, sender_id, content, type, metadata, sent_at, created_at)
VALUES (@conversation_id, @sender_id, @content, @type, sqlc.narg('metadata')::jsonb, @sent_at, @sent_at)
RETURNING *;

-- name: TouchConversation :exec
UPDATE conversations
SET last_message_at = GREATEST(COALESCE(last_message_at, @at), @at),
    status = CASE WHEN status = 'archived' THEN 'active' ELSE status END,
    updated_at = @at
WHERE id = @id;

-- name: GetMessage :one
SELECT * FROM messages
WHERE conversation_id = @conversation_id AND id = @id AND deleted_at IS NULL;

-- name: ListConversations :many
SELECT c.*,
       COALESCE(c.last_message_at, c.created_at)::timestamptz AS activity_at,
       -- No message yet: last_id is the nil UUID.
       COALESCE(lm.id, '00000000-0000-0000-0000-000000000000'::uuid)::uuid AS last_id,
       COALESCE(lm.content, '')::text AS last_content, COALESCE(lm.type, '')::text AS last_type,
       COALESCE(lm.sender_id, '00000000-0000-0000-0000-000000000000'::uuid)::uuid AS last_sender_id,
       COALESCE(lm.sent_at, c.created_at)::timestamptz AS last_sent_at,
       (SELECT count(*) FROM messages u
        WHERE u.conversation_id = c.id AND u.sender_id <> @user_id
          AND u.read_at IS NULL AND u.deleted_at IS NULL)::int AS unread_count
FROM conversations c
LEFT JOIN LATERAL (
    SELECT m.id, m.content, m.type, m.sender_id, m.sent_at FROM messages m
    WHERE m.conversation_id = c.id AND m.deleted_at IS NULL
    ORDER BY m.sent_at DESC, m.id DESC
    LIMIT 1
) lm ON true
WHERE (c.seeker_id = @user_id OR c.employer_id = @user_id)
  AND c.status = @status
  AND (sqlc.narg('after_at')::timestamptz IS NULL
       OR (COALESCE(c.last_message_at, c.created_at), c.id) < (sqlc.narg('after_at')::timestamptz, sqlc.narg('after_id')::uuid))
ORDER BY COALESCE(c.last_message_at, c.created_at) DESC, c.id DESC
LIMIT @lim;

-- name: GetConversationRow :one
SELECT c.*,
       COALESCE(c.last_message_at, c.created_at)::timestamptz AS activity_at,
       -- No message yet: last_id is the nil UUID.
       COALESCE(lm.id, '00000000-0000-0000-0000-000000000000'::uuid)::uuid AS last_id,
       COALESCE(lm.content, '')::text AS last_content, COALESCE(lm.type, '')::text AS last_type,
       COALESCE(lm.sender_id, '00000000-0000-0000-0000-000000000000'::uuid)::uuid AS last_sender_id,
       COALESCE(lm.sent_at, c.created_at)::timestamptz AS last_sent_at,
       (SELECT count(*) FROM messages u
        WHERE u.conversation_id = c.id AND u.sender_id <> @user_id
          AND u.read_at IS NULL AND u.deleted_at IS NULL)::int AS unread_count
FROM conversations c
LEFT JOIN LATERAL (
    SELECT m.id, m.content, m.type, m.sender_id, m.sent_at FROM messages m
    WHERE m.conversation_id = c.id AND m.deleted_at IS NULL
    ORDER BY m.sent_at DESC, m.id DESC
    LIMIT 1
) lm ON true
WHERE c.id = @id AND (c.seeker_id = @user_id OR c.employer_id = @user_id);

-- name: ListMessages :many
SELECT * FROM messages
WHERE conversation_id = @conversation_id AND deleted_at IS NULL
  AND (sqlc.narg('before_at')::timestamptz IS NULL
       OR (sent_at, id) < (sqlc.narg('before_at')::timestamptz, sqlc.narg('before_id')::uuid))
ORDER BY sent_at DESC, id DESC
LIMIT @lim;

-- name: MarkRead :many
UPDATE messages SET read_at = @now
WHERE conversation_id = @conversation_id AND sender_id <> @reader_id
  AND read_at IS NULL AND deleted_at IS NULL
  AND (sqlc.narg('up_to_at')::timestamptz IS NULL
       OR (sent_at, id) <= (sqlc.narg('up_to_at')::timestamptz, sqlc.narg('up_to_id')::uuid))
RETURNING *;

-- name: SharesConversation :one
SELECT EXISTS (
    SELECT 1 FROM conversations
    WHERE (seeker_id = @a AND employer_id = @b) OR (seeker_id = @b AND employer_id = @a)
)::bool;

-- name: PartnerIDs :many
SELECT DISTINCT CASE WHEN seeker_id = @user_id THEN employer_id ELSE seeker_id END::uuid AS partner_id
FROM conversations
WHERE seeker_id = @user_id OR employer_id = @user_id;

-- name: UnreadDue :many
-- The unread, unnotified messages of non-blocked conversations sent in the
-- window, oldest first (FR-413). A sender whose earlier message to this
-- conversation was already notified and is still unread is skipped: one
-- email per burst until the recipient reads (ADR-0023 §14).
SELECT m.id, m.conversation_id, m.sender_id, m.sent_at,
       CASE WHEN m.sender_id = c.seeker_id THEN c.employer_id ELSE c.seeker_id END::uuid AS recipient_id
FROM messages m
JOIN conversations c ON c.id = m.conversation_id
WHERE m.read_at IS NULL AND m.unread_notified_at IS NULL AND m.deleted_at IS NULL
  AND m.type <> 'system'
  AND m.sent_at <= @sent_before AND m.sent_at > @sent_after
  AND c.status <> 'blocked'
  AND NOT EXISTS (
      SELECT 1 FROM messages n
      WHERE n.conversation_id = m.conversation_id AND n.sender_id = m.sender_id
        AND n.read_at IS NULL AND n.unread_notified_at IS NOT NULL AND n.deleted_at IS NULL)
ORDER BY m.sent_at, m.id
LIMIT @lim
FOR UPDATE OF m SKIP LOCKED;

-- name: MarkNotified :exec
UPDATE messages SET unread_notified_at = @now WHERE id = ANY(@ids::uuid[]);

-- name: UpsertPresence :exec
INSERT INTO presence (user_id, status, last_seen, updated_at)
VALUES (@user_id, @status, sqlc.narg('last_seen')::timestamptz, @now)
ON CONFLICT (user_id) DO UPDATE
SET status = EXCLUDED.status, last_seen = EXCLUDED.last_seen, updated_at = EXCLUDED.updated_at;

-- name: GetPresence :one
SELECT * FROM presence WHERE user_id = @user_id;

-- name: UserAttachmentKeys :many
SELECT (m.metadata ->> 'file_url')::text AS object_key
FROM messages m
JOIN conversations c ON c.id = m.conversation_id
WHERE (c.seeker_id = @user_id OR c.employer_id = @user_id)
  AND m.type = 'file' AND m.metadata ? 'file_url';

-- name: DeleteUserConversations :exec
DELETE FROM conversations WHERE seeker_id = @user_id OR employer_id = @user_id;

-- name: DeleteUserPresence :exec
DELETE FROM presence WHERE user_id = @user_id;
