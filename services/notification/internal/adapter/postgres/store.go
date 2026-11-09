package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// Store implements notify.Store over the notification schema.
type Store struct {
	tx pgtx.Runner
	q  *sqlc.Queries
}

var _ notify.Store = (*Store)(nil)

// NewStore builds a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{tx: pgtx.Pool{DB: pool}, q: sqlc.New(pool)}
}

// InTx implements notify.Store.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context, tx notify.Tx) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, s.Bind(tx))
	})
}

// Bind runs the use cases inside tx, the transaction of an event consumer.
func (s *Store) Bind(tx pgx.Tx) notify.Tx { return &txRepo{q: sqlc.New(tx)} }

// ClaimDueEmails implements notify.Store.
func (s *Store) ClaimDueEmails(ctx context.Context, now, leaseUntil time.Time, limit int) ([]domain.EmailLog, error) {
	rows, err := s.q.ClaimDueEmails(ctx, sqlc.ClaimDueEmailsParams{LeaseUntil: leaseUntil, Now: now, Lim: int64(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.EmailLog, 0, len(rows))
	for _, r := range rows {
		e, err := emailFromRow(r)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// MarkEmailSent implements notify.Store.
func (s *Store) MarkEmailSent(ctx context.Context, id uuid.UUID, providerID *string, at time.Time) error {
	return s.q.MarkEmailSent(ctx, sqlc.MarkEmailSentParams{ID: id, ProviderMessageID: providerID, SentAt: &at})
}

// MarkEmailRetry implements notify.Store.
func (s *Store) MarkEmailRetry(ctx context.Context, id uuid.UUID, errMsg string, next time.Time) error {
	return s.q.MarkEmailRetry(ctx, sqlc.MarkEmailRetryParams{ID: id, ErrorMessage: &errMsg, NextAttemptAt: next})
}

// MarkEmailFailed implements notify.Store.
func (s *Store) MarkEmailFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	return s.q.MarkEmailFailed(ctx, sqlc.MarkEmailFailedParams{ID: id, ErrorMessage: &errMsg})
}

// ReleaseEmail implements notify.Store.
func (s *Store) ReleaseEmail(ctx context.Context, id uuid.UUID, now time.Time) error {
	return s.q.ReleaseEmail(ctx, sqlc.ReleaseEmailParams{ID: id, NextAttemptAt: now})
}

// Purge implements notify.Store.
func (s *Store) Purge(ctx context.Context, notificationsBefore, emailsBefore, erasedBefore time.Time) error {
	if _, err := s.q.DeleteNotificationsBefore(ctx, notificationsBefore); err != nil {
		return err
	}
	if _, err := s.q.DeleteEmailLogsBefore(ctx, emailsBefore); err != nil {
		return err
	}
	_, err := s.q.DeleteErasedUsersBefore(ctx, erasedBefore)
	return err
}

type txRepo struct{ q *sqlc.Queries }

var _ notify.Tx = (*txRepo)(nil)

func (r *txRepo) InsertNotification(ctx context.Context, n domain.Notification) error {
	data, err := json.Marshal(n.Data)
	if err != nil {
		return err
	}
	return r.q.InsertNotification(ctx, sqlc.InsertNotificationParams{
		ID: n.ID, UserID: n.UserID, Type: string(n.Type), Title: n.Title, Body: n.Body, Data: data,
		Channel: string(n.Channel), SentAt: n.SentAt, CreatedAt: n.CreatedAt,
	})
}

func filterArgs(f notify.Filter) (*bool, *string) {
	var t *string
	if f.Type != nil {
		s := string(*f.Type)
		t = &s
	}
	return f.IsRead, t
}

func (r *txRepo) ListNotifications(ctx context.Context, userID uuid.UUID, f notify.Filter, limit, offset int) ([]domain.Notification, error) {
	isRead, typ := filterArgs(f)
	rows, err := r.q.ListNotifications(ctx, sqlc.ListNotificationsParams{
		UserID: userID, IsRead: isRead, Type: typ, Lim: int64(limit), Off: int64(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Notification, 0, len(rows))
	for _, row := range rows {
		n, err := notificationFromRow(row)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (r *txRepo) CountTotals(ctx context.Context, userID uuid.UUID, f notify.Filter) (int64, int64, error) {
	isRead, typ := filterArgs(f)
	row, err := r.q.CountNotificationTotals(ctx, sqlc.CountNotificationTotalsParams{UserID: userID, IsRead: isRead, Type: typ})
	return row.Total, row.Unread, err
}

func (r *txRepo) MarkErased(ctx context.Context, userID uuid.UUID, at time.Time) error {
	return r.q.MarkUserErased(ctx, sqlc.MarkUserErasedParams{UserID: userID, ErasedAt: at})
}

func (r *txRepo) IsErased(ctx context.Context, userID uuid.UUID) (bool, error) {
	return r.q.IsUserErased(ctx, userID)
}

func (r *txRepo) MarkRead(ctx context.Context, userID, id uuid.UUID, at time.Time) (domain.Notification, error) {
	row, err := r.q.MarkNotificationRead(ctx, sqlc.MarkNotificationReadParams{ID: id, UserID: userID, At: &at})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Notification{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Notification{}, err
	}
	return notificationFromRow(row)
}

func (r *txRepo) MarkAllRead(ctx context.Context, userID uuid.UUID, at time.Time) (int64, error) {
	return r.q.MarkAllNotificationsRead(ctx, sqlc.MarkAllNotificationsReadParams{UserID: userID, At: &at})
}

func (r *txRepo) DeleteNotification(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	n, err := r.q.DeleteNotification(ctx, sqlc.DeleteNotificationParams{ID: id, UserID: userID})
	return n == 1, err
}

func prefsFromRow(p sqlc.NotificationPreference) domain.Preferences {
	return domain.Preferences{
		EmailNotifications: p.EmailNotifications, ApplicationStatus: p.ApplicationStatus,
		JobAlerts: p.JobAlerts, Messages: p.Messages, System: p.System,
	}
}

func (r *txRepo) Preferences(ctx context.Context, userID uuid.UUID) (domain.Preferences, error) {
	p, err := r.q.GetPreferences(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DefaultPreferences(), nil
	}
	if err != nil {
		return domain.Preferences{}, err
	}
	return prefsFromRow(p), nil
}

func (r *txRepo) PatchPreferences(ctx context.Context, userID uuid.UUID, p domain.PreferencesPatch, at time.Time) (domain.Preferences, error) {
	row, err := r.q.PatchPreferences(ctx, sqlc.PatchPreferencesParams{
		UserID: userID, EmailNotifications: p.EmailNotifications, ApplicationStatus: p.ApplicationStatus,
		JobAlerts: p.JobAlerts, Messages: p.Messages, System: p.System, UpdatedAt: at,
	})
	if err != nil {
		return domain.Preferences{}, err
	}
	return prefsFromRow(row), nil
}

func (r *txRepo) UpsertContact(ctx context.Context, userID uuid.UUID, email string, sourceEventID uuid.UUID, at time.Time) error {
	return r.q.UpsertContact(ctx, sqlc.UpsertContactParams{UserID: userID, Email: email, SourceEventID: sourceEventID, UpdatedAt: at})
}

func (r *txRepo) ContactEmail(ctx context.Context, userID uuid.UUID) (string, bool, error) {
	email, err := r.q.GetContactEmail(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return email, err == nil, err
}

func (r *txRepo) EraseUser(ctx context.Context, userID uuid.UUID) error {
	if err := r.q.DeleteUserNotifications(ctx, userID); err != nil {
		return err
	}
	msg := notify.RecipientDeletedMessage
	if err := r.q.FailQueuedEmailsOfContact(ctx, sqlc.FailQueuedEmailsOfContactParams{UserID: userID, ErrorMessage: &msg}); err != nil {
		return err
	}
	if err := r.q.DeleteContact(ctx, userID); err != nil {
		return err
	}
	return r.q.DeletePreferences(ctx, userID)
}

func (r *txRepo) InsertEmail(ctx context.Context, e domain.EmailLog) error {
	var data []byte
	if e.Data != nil {
		var err error
		if data, err = json.Marshal(e.Data); err != nil {
			return err
		}
	}
	var tpl *string
	if e.Template != "" {
		tpl = &e.Template
	}
	return r.q.InsertEmailLog(ctx, sqlc.InsertEmailLogParams{
		ID: e.ID, RecipientEmail: e.Recipient, Subject: e.Subject, TemplateName: tpl, TemplateData: data,
		Status: string(e.Status), ProviderMessageID: e.ProviderMessageID, ErrorMessage: e.Error,
		AttemptCount: int64(e.Attempts), NextAttemptAt: e.NextAttemptAt, SentAt: e.SentAt, CreatedAt: e.CreatedAt,
	})
}

func notificationFromRow(r sqlc.Notification) (domain.Notification, error) {
	data := map[string]any{}
	if len(r.Data) > 0 {
		if err := json.Unmarshal(r.Data, &data); err != nil {
			return domain.Notification{}, err
		}
		if data == nil {
			data = map[string]any{}
		}
	}
	return domain.Notification{
		ID: r.ID, UserID: r.UserID, Type: domain.Type(r.Type), Title: r.Title, Body: r.Body, Data: data,
		Channel: domain.Channel(r.Channel), IsRead: r.IsRead, ReadAt: r.ReadAt, SentAt: r.SentAt, CreatedAt: r.CreatedAt,
	}, nil
}

func emailFromRow(r sqlc.EmailLog) (domain.EmailLog, error) {
	var data map[string]string
	if len(r.TemplateData) > 0 {
		if err := json.Unmarshal(r.TemplateData, &data); err != nil {
			return domain.EmailLog{}, err
		}
	}
	tpl := ""
	if r.TemplateName != nil {
		tpl = *r.TemplateName
	}
	return domain.EmailLog{
		ID: r.ID, Recipient: r.RecipientEmail, Subject: r.Subject, Template: tpl, Data: data,
		Status: domain.EmailStatus(r.Status), ProviderMessageID: r.ProviderMessageID, Error: r.ErrorMessage,
		Attempts: int(r.AttemptCount), NextAttemptAt: r.NextAttemptAt, SentAt: r.SentAt, CreatedAt: r.CreatedAt,
	}, nil
}
