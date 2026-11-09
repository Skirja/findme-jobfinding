package notify

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// Config holds the settings of the use cases.
type Config struct {
	// WebOrigin is the origin of the web app, for links in emails.
	WebOrigin string
	// From is the sender of every email.
	From string
	// SendTimeout bounds one provider call; zero is EmailSendTimeout.
	SendTimeout time.Duration
}

// Deps are the ports the use cases need.
type Deps struct {
	Store  Store
	Mailer mail.Sender
	Clock  func() time.Time
	Logger *slog.Logger
}

// Service implements the Notification use cases.
type Service struct {
	cfg    Config
	store  Store
	mailer mail.Sender
	clock  func() time.Time
	logger *slog.Logger
}

// New builds a Service; a nil clock is time.Now and a nil logger discards.
func New(cfg Config, d Deps) *Service {
	s := &Service{cfg: cfg, store: d.Store, mailer: d.Mailer, clock: d.Clock, logger: d.Logger}
	if s.clock == nil {
		s.clock = time.Now
	}
	if s.logger == nil {
		s.logger = slog.New(slog.DiscardHandler)
	}
	if s.cfg.SendTimeout <= 0 {
		s.cfg.SendTimeout = EmailSendTimeout
	}
	return s
}

func (s *Service) now() time.Time { return s.clock().UTC() }

// Paging defaults of the list (API.md §1.6).
const (
	DefaultPerPage = 20
	MaxPerPage     = 100
)

// ListQuery is one page of the caller's notifications.
type ListQuery struct {
	IsRead  *bool
	Type    *domain.Type
	Page    int
	PerPage int
}

// Page is a page of notifications with the totals of the list.
type Page struct {
	Items   []domain.Notification
	Page    int
	PerPage int
	// Total counts the notifications that match the filters.
	Total int64
	// Unread counts every unread notification of the user.
	Unread int64
}

// List returns one page of the user's notifications, newest first (FR-902).
func (s *Service) List(ctx context.Context, userID uuid.UUID, q ListQuery) (Page, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 {
		q.PerPage = DefaultPerPage
	}
	q.PerPage = min(q.PerPage, MaxPerPage)
	f := Filter{IsRead: q.IsRead, Type: q.Type}
	out := Page{Page: q.Page, PerPage: q.PerPage}
	err := s.store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		if out.Items, err = tx.ListNotifications(ctx, userID, f, q.PerPage, (q.Page-1)*q.PerPage); err != nil {
			return err
		}
		out.Total, out.Unread, err = tx.CountTotals(ctx, userID, f)
		return err
	})
	return out, err
}

// MarkRead marks one of the user's notifications as read (FR-903).
func (s *Service) MarkRead(ctx context.Context, userID, id uuid.UUID) (domain.Notification, error) {
	var n domain.Notification
	err := s.store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		n, err = tx.MarkRead(ctx, userID, id, s.now())
		return err
	})
	return n, err
}

// MarkAllRead marks every unread notification of the user as read and
// returns how many changed (FR-904).
func (s *Service) MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error) {
	var n int64
	err := s.store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		n, err = tx.MarkAllRead(ctx, userID, s.now())
		return err
	})
	return n, err
}

// Delete removes one of the user's notifications (FR-905).
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		ok, err := tx.DeleteNotification(ctx, userID, id)
		if err == nil && !ok {
			err = domain.ErrNotFound
		}
		return err
	})
}

// Preferences returns the user's preferences (FR-907).
func (s *Service) Preferences(ctx context.Context, userID uuid.UUID) (domain.Preferences, error) {
	var p domain.Preferences
	err := s.store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		p, err = tx.Preferences(ctx, userID)
		return err
	})
	return p, err
}

// UpdatePreferences applies a partial update (FR-907).
func (s *Service) UpdatePreferences(ctx context.Context, userID uuid.UUID, patch domain.PreferencesPatch) (domain.Preferences, error) {
	var p domain.Preferences
	err := s.store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		p, err = tx.PatchPreferences(ctx, userID, patch, s.now())
		return err
	})
	return p, err
}

// RecordEmail writes an email log row for an email sent outside the queue
// (the transactional emails of SendTransactionalEmail, FR-908).
func (s *Service) RecordEmail(ctx context.Context, e domain.EmailLog) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.Must(uuid.NewV7())
	}
	now := s.now()
	if e.CreatedAt.IsZero() {
		e.CreatedAt = now
	}
	e.NextAttemptAt = now
	return s.store.InTx(ctx, func(ctx context.Context, tx Tx) error { return tx.InsertEmail(ctx, e) })
}

// RecipientDeletedMessage is the error_message of an email cancelled
// because its recipient deleted the account.
const RecipientDeletedMessage = "recipient account deleted"

// Retention of the notification data (ERD §15.3).
const (
	NotificationRetention = 180 * 24 * time.Hour
	EmailLogRetention     = 90 * 24 * time.Hour
	// ErasedRetention keeps a tombstone while an event about the user can
	// still arrive: stream max_age 7 days plus the 14-day DLQ.
	ErasedRetention = 30 * 24 * time.Hour
)

// PurgeExpired hard-deletes notifications and email logs past retention.
func (s *Service) PurgeExpired(ctx context.Context) error {
	now := s.now()
	return s.store.Purge(ctx, now.Add(-NotificationRetention), now.Add(-EmailLogRetention), now.Add(-ErasedRetention))
}
