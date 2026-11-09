-- name: InsertEmailLog :exec
INSERT INTO email_logs (id, recipient_email, subject, template_name, template_data, status,
    provider_message_id, error_message, attempt_count, next_attempt_at, sent_at, created_at)
VALUES (@id, @recipient_email, @subject, @template_name, @template_data, @status,
    @provider_message_id, @error_message, sqlc.arg(attempt_count)::bigint, @next_attempt_at, @sent_at, @created_at);

-- name: ClaimDueEmails :many
-- Leases due queued emails: the attempt is counted and the row is hidden
-- until lease_until, so another replica does not send it at the same time
-- and a crash mid-send retries it later.
UPDATE email_logs
SET attempt_count = attempt_count + 1, next_attempt_at = @lease_until
WHERE id IN (
    SELECT e.id FROM email_logs e
    WHERE e.status = 'queued' AND e.next_attempt_at <= @now
    ORDER BY e.next_attempt_at
    LIMIT sqlc.arg(lim)::bigint
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: MarkEmailSent :exec
-- A row cancelled while its send was in flight (account erased) is still
-- recorded as sent: the provider accepted it.
UPDATE email_logs
SET status = 'sent', provider_message_id = @provider_message_id, sent_at = @sent_at, error_message = NULL
WHERE id = @id AND status IN ('queued', 'failed');

-- name: MarkEmailRetry :exec
UPDATE email_logs SET error_message = @error_message, next_attempt_at = @next_attempt_at
WHERE id = @id AND status = 'queued';

-- name: MarkEmailFailed :exec
UPDATE email_logs SET status = 'failed', error_message = @error_message
WHERE id = @id AND status = 'queued';

-- name: DeleteEmailLogsBefore :execrows
DELETE FROM email_logs WHERE created_at < @before;

-- name: FailQueuedEmailsOfContact :exec
-- Cancels the emails still queued to a user's contact when the account is
-- deleted (ERD §15.4).
UPDATE email_logs SET status = 'failed', error_message = @error_message
WHERE status = 'queued'
  AND recipient_email = (SELECT c.email FROM recipient_contacts c WHERE c.user_id = @user_id);

-- name: ReleaseEmail :exec
-- Hands back an email whose send was interrupted by a shutdown.
UPDATE email_logs
SET attempt_count = GREATEST(attempt_count - 1, 0), next_attempt_at = @next_attempt_at
WHERE id = @id AND status = 'queued';
