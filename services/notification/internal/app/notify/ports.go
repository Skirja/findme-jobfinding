// Package notify holds the use cases of the Notification service (SRS
// FR-901–FR-909): the caller's inbox and preferences, the dispatch of
// domain events to in-app notifications and queued emails, the email
// worker that delivers the queue with retries, and the retention purge.
// Adapters implement the ports in this file.
package notify

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// Filter narrows a notification list (FR-902); nil fields match all.
type Filter struct {
	IsRead *bool
	Type   *domain.Type
}

// Tx is the unit of work over the notification schema. Every notification
// query is scoped by user, so another user's notification is
// domain.ErrNotFound.
type Tx interface {
	InsertNotification(ctx context.Context, n domain.Notification) error
	// ListNotifications returns the user's notifications, newest first.
	ListNotifications(ctx context.Context, userID uuid.UUID, f Filter, limit, offset int) ([]domain.Notification, error)
	// CountTotals returns, in one snapshot, how many notifications match f
	// and how many of the user's notifications are unread.
	CountTotals(ctx context.Context, userID uuid.UUID, f Filter) (total, unread int64, err error)
	// MarkRead sets is_read and keeps the first read_at.
	MarkRead(ctx context.Context, userID, id uuid.UUID, at time.Time) (domain.Notification, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID, at time.Time) (int64, error)
	DeleteNotification(ctx context.Context, userID, id uuid.UUID) (bool, error)

	// Preferences returns the defaults when the user has no row.
	Preferences(ctx context.Context, userID uuid.UUID) (domain.Preferences, error)
	PatchPreferences(ctx context.Context, userID uuid.UUID, p domain.PreferencesPatch, at time.Time) (domain.Preferences, error)

	UpsertContact(ctx context.Context, userID uuid.UUID, email string, sourceEventID uuid.UUID, at time.Time) error
	// ContactEmail reports false when the user has no contact.
	ContactEmail(ctx context.Context, userID uuid.UUID) (string, bool, error)
	// EraseUser deletes the user's notifications, contact and preferences
	// and fails the emails still queued to the contact (ERD §15.4), so
	// nothing is sent after the account is gone.
	EraseUser(ctx context.Context, userID uuid.UUID) error
	// MarkErased records the tombstone of an erased user; IsErased reads it.
	MarkErased(ctx context.Context, userID uuid.UUID, at time.Time) error
	IsErased(ctx context.Context, userID uuid.UUID) (bool, error)

	InsertEmail(ctx context.Context, e domain.EmailLog) error
}

// Store runs fn in one database transaction, committing only when fn
// returns nil, and runs the single-statement email queue operations.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error

	// ClaimDueEmails leases up to limit queued emails due at now: each
	// attempt is counted and the row is hidden until leaseUntil.
	ClaimDueEmails(ctx context.Context, now, leaseUntil time.Time, limit int) ([]domain.EmailLog, error)
	MarkEmailSent(ctx context.Context, id uuid.UUID, providerID *string, at time.Time) error
	MarkEmailRetry(ctx context.Context, id uuid.UUID, errMsg string, next time.Time) error
	MarkEmailFailed(ctx context.Context, id uuid.UUID, errMsg string) error
	// ReleaseEmail hands a claimed email back, due at now, and un-counts
	// the attempt (the send was interrupted, not refused).
	ReleaseEmail(ctx context.Context, id uuid.UUID, now time.Time) error
	// Purge deletes notifications created before notificationsBefore, email
	// logs created before emailsBefore (ERD §15.3) and tombstones recorded
	// before erasedBefore.
	Purge(ctx context.Context, notificationsBefore, emailsBefore, erasedBefore time.Time) error
}
