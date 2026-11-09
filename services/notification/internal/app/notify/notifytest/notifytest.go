// Package notifytest holds in-memory fakes of the notify ports for tests.
package notifytest

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

type contact struct {
	email   string
	eventID uuid.UUID
}

type state struct {
	erased        map[uuid.UUID]time.Time
	notifications []domain.Notification
	prefs         map[uuid.UUID]domain.Preferences
	contacts      map[uuid.UUID]contact
	emails        []domain.EmailLog
}

func (s state) clone() state {
	return state{
		erased:        maps.Clone(s.erased),
		notifications: slices.Clone(s.notifications),
		prefs:         maps.Clone(s.prefs),
		contacts:      maps.Clone(s.contacts),
		emails:        slices.Clone(s.emails),
	}
}

// Store is an in-memory notify.Store. A transaction works on a copy that
// replaces the state only when fn succeeds.
type Store struct {
	mu sync.Mutex
	st state
}

var _ notify.Store = (*Store)(nil)

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{st: state{erased: map[uuid.UUID]time.Time{}, prefs: map[uuid.UUID]domain.Preferences{}, contacts: map[uuid.UUID]contact{}}}
}

// InTx implements notify.Store.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context, tx notify.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx := &memTx{st: s.st.clone()}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	s.st = tx.st
	return nil
}

// NotificationsOf returns the user's notifications in insertion order.
func (s *Store) NotificationsOf(userID uuid.UUID) []domain.Notification {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Notification
	for _, n := range s.st.notifications {
		if n.UserID == userID {
			out = append(out, n)
		}
	}
	return out
}

// NotificationsOfAll returns every notification in insertion order.
func (s *Store) NotificationsOfAll() []domain.Notification {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.st.notifications)
}

// Emails returns every email log row in insertion order.
func (s *Store) Emails() []domain.EmailLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.st.emails)
}

// ContactEmail returns the user's contact, or "".
func (s *Store) ContactEmail(userID uuid.UUID) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st.contacts[userID].email
}

// HasPreferences reports whether the user has a preferences row.
func (s *Store) HasPreferences(userID uuid.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.st.prefs[userID]
	return ok
}

// ClaimDueEmails implements notify.Store.
func (s *Store) ClaimDueEmails(_ context.Context, now, leaseUntil time.Time, limit int) ([]domain.EmailLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.EmailLog
	for i, e := range s.st.emails {
		if len(out) == limit {
			break
		}
		if e.Status == domain.EmailQueued && !e.NextAttemptAt.After(now) {
			e.Attempts++
			e.NextAttemptAt = leaseUntil
			s.st.emails[i] = e
			out = append(out, e)
		}
	}
	return out, nil
}

func (s *Store) update(id uuid.UUID, f func(e *domain.EmailLog)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.st.emails {
		if s.st.emails[i].ID == id && s.st.emails[i].Status == domain.EmailQueued {
			f(&s.st.emails[i])
		}
	}
}

// MarkEmailSent implements notify.Store.
func (s *Store) MarkEmailSent(_ context.Context, id uuid.UUID, providerID *string, at time.Time) error {
	s.update(id, func(e *domain.EmailLog) {
		e.Status, e.ProviderMessageID, e.SentAt, e.Error = domain.EmailSent, providerID, &at, nil
	})
	return nil
}

// MarkEmailRetry implements notify.Store.
func (s *Store) MarkEmailRetry(_ context.Context, id uuid.UUID, errMsg string, next time.Time) error {
	s.update(id, func(e *domain.EmailLog) { e.Error, e.NextAttemptAt = &errMsg, next })
	return nil
}

// MarkEmailFailed implements notify.Store.
func (s *Store) MarkEmailFailed(_ context.Context, id uuid.UUID, errMsg string) error {
	s.update(id, func(e *domain.EmailLog) { e.Status, e.Error = domain.EmailFailed, &errMsg })
	return nil
}

// ReleaseEmail implements notify.Store.
func (s *Store) ReleaseEmail(_ context.Context, id uuid.UUID, now time.Time) error {
	s.update(id, func(e *domain.EmailLog) { e.Attempts, e.NextAttemptAt = max(e.Attempts-1, 0), now })
	return nil
}

// Purge implements notify.Store.
func (s *Store) Purge(_ context.Context, notificationsBefore, emailsBefore, erasedBefore time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	maps.DeleteFunc(s.st.erased, func(_ uuid.UUID, at time.Time) bool { return at.Before(erasedBefore) })
	s.st.notifications = slices.DeleteFunc(s.st.notifications, func(n domain.Notification) bool { return n.CreatedAt.Before(notificationsBefore) })
	s.st.emails = slices.DeleteFunc(s.st.emails, func(e domain.EmailLog) bool { return e.CreatedAt.Before(emailsBefore) })
	return nil
}

type memTx struct{ st state }

func match(n domain.Notification, userID uuid.UUID, f notify.Filter) bool {
	return n.UserID == userID && (f.IsRead == nil || n.IsRead == *f.IsRead) && (f.Type == nil || n.Type == *f.Type)
}

func (t *memTx) InsertNotification(_ context.Context, n domain.Notification) error {
	t.st.notifications = append(t.st.notifications, n)
	return nil
}

func (t *memTx) ListNotifications(_ context.Context, userID uuid.UUID, f notify.Filter, limit, offset int) ([]domain.Notification, error) {
	var out []domain.Notification
	for i := len(t.st.notifications) - 1; i >= 0; i-- {
		if n := t.st.notifications[i]; match(n, userID, f) {
			out = append(out, n)
		}
	}
	if offset >= len(out) {
		return nil, nil
	}
	return out[offset:min(offset+limit, len(out))], nil
}

func (t *memTx) CountTotals(_ context.Context, userID uuid.UUID, f notify.Filter) (int64, int64, error) {
	var total, unread int64
	for _, n := range t.st.notifications {
		if match(n, userID, f) {
			total++
		}
		if n.UserID == userID && !n.IsRead {
			unread++
		}
	}
	return total, unread, nil
}

func (t *memTx) MarkErased(_ context.Context, userID uuid.UUID, at time.Time) error {
	if _, ok := t.st.erased[userID]; !ok {
		t.st.erased[userID] = at
	}
	return nil
}

func (t *memTx) IsErased(_ context.Context, userID uuid.UUID) (bool, error) {
	_, ok := t.st.erased[userID]
	return ok, nil
}

func (t *memTx) MarkRead(_ context.Context, userID, id uuid.UUID, at time.Time) (domain.Notification, error) {
	for i, n := range t.st.notifications {
		if n.ID == id && n.UserID == userID {
			if n.ReadAt == nil {
				n.ReadAt = &at
			}
			n.IsRead = true
			t.st.notifications[i] = n
			return n, nil
		}
	}
	return domain.Notification{}, domain.ErrNotFound
}

func (t *memTx) MarkAllRead(_ context.Context, userID uuid.UUID, at time.Time) (int64, error) {
	var c int64
	for i, n := range t.st.notifications {
		if n.UserID == userID && !n.IsRead {
			n.IsRead, n.ReadAt = true, &at
			t.st.notifications[i] = n
			c++
		}
	}
	return c, nil
}

func (t *memTx) DeleteNotification(_ context.Context, userID, id uuid.UUID) (bool, error) {
	before := len(t.st.notifications)
	t.st.notifications = slices.DeleteFunc(t.st.notifications, func(n domain.Notification) bool { return n.ID == id && n.UserID == userID })
	return len(t.st.notifications) < before, nil
}

func (t *memTx) Preferences(_ context.Context, userID uuid.UUID) (domain.Preferences, error) {
	if p, ok := t.st.prefs[userID]; ok {
		return p, nil
	}
	return domain.DefaultPreferences(), nil
}

func (t *memTx) PatchPreferences(ctx context.Context, userID uuid.UUID, patch domain.PreferencesPatch, _ time.Time) (domain.Preferences, error) {
	p, _ := t.Preferences(ctx, userID)
	p = p.Apply(patch)
	t.st.prefs[userID] = p
	return p, nil
}

func (t *memTx) UpsertContact(_ context.Context, userID uuid.UUID, email string, eventID uuid.UUID, _ time.Time) error {
	t.st.contacts[userID] = contact{email: email, eventID: eventID}
	return nil
}

func (t *memTx) ContactEmail(_ context.Context, userID uuid.UUID) (string, bool, error) {
	c, ok := t.st.contacts[userID]
	return c.email, ok, nil
}

func (t *memTx) EraseUser(_ context.Context, userID uuid.UUID) error {
	t.st.notifications = slices.DeleteFunc(t.st.notifications, func(n domain.Notification) bool { return n.UserID == userID })
	if c, ok := t.st.contacts[userID]; ok {
		msg := notify.RecipientDeletedMessage
		for i, e := range t.st.emails {
			if e.Recipient == c.email && e.Status == domain.EmailQueued {
				t.st.emails[i].Status, t.st.emails[i].Error = domain.EmailFailed, &msg
			}
		}
	}
	delete(t.st.contacts, userID)
	delete(t.st.prefs, userID)
	return nil
}

func (t *memTx) InsertEmail(_ context.Context, e domain.EmailLog) error {
	t.st.emails = append(t.st.emails, e)
	return nil
}

// Mailer is a fake mail.Sender. Call n fails with Errs[n] when set (or
// always with Always) and otherwise returns IDs[n] ("" when absent). With
// Hang, every call blocks until its context ends.
type Mailer struct {
	mu     sync.Mutex
	Errs   []error
	IDs    []string
	Always error
	Hang   bool
	Sent   []mail.Message
	calls  int
}

// Send implements mail.Sender.
func (m *Mailer) Send(ctx context.Context, msg mail.Message) (string, error) {
	if m.Hang {
		<-ctx.Done()
		return "", ctx.Err()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.calls
	m.calls++
	if m.Always != nil {
		return "", m.Always
	}
	if i < len(m.Errs) && m.Errs[i] != nil {
		return "", m.Errs[i]
	}
	m.Sent = append(m.Sent, msg)
	if i < len(m.IDs) {
		return m.IDs[i], nil
	}
	return "", nil
}
