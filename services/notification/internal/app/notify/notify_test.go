package notify_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify/notifytest"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

type env struct {
	svc    *notify.Service
	store  *notifytest.Store
	mailer *notifytest.Mailer
	now    time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{store: notifytest.NewStore(), mailer: &notifytest.Mailer{}, now: time.Date(2026, 11, 10, 8, 0, 0, 0, time.UTC)}
	e.svc = notify.New(notify.Config{WebOrigin: "https://findme.test", From: "FINDME <no-reply@findme.test>"}, notify.Deps{
		Store:  e.store,
		Mailer: e.mailer,
		Clock:  func() time.Time { return e.now },
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	return e
}

func (e *env) tx(t *testing.T, fn func(ctx context.Context, tx notify.Tx) error) {
	t.Helper()
	if err := e.store.InTx(t.Context(), fn); err != nil {
		t.Fatal(err)
	}
}

func (e *env) register(t *testing.T, id uuid.UUID, email, role string) {
	t.Helper()
	e.tx(t, func(ctx context.Context, tx notify.Tx) error {
		return e.svc.OnUserRegistered(ctx, tx, uuid.Must(uuid.NewV7()), notify.Registration{
			UserID: id, Email: email, FullName: "Budi Santoso", Role: role,
		})
	})
}

func (e *env) verification(t *testing.T, owner uuid.UUID, status string, reason *string) {
	t.Helper()
	e.tx(t, func(ctx context.Context, tx notify.Tx) error {
		return e.svc.OnOrganizationVerificationUpdated(ctx, tx, notify.VerificationUpdate{
			OrganizationID: uuid.Must(uuid.NewV7()), OrganizationType: "company", OwnerUserID: owner,
			Status: status, Reason: reason,
		})
	})
}

// TC-NOTIF-901, TC-NOTIF-909: a registration builds the contact
// projection, a system welcome notification and a queued welcome email;
// an admin account gets only the contact.
func TestTC_NOTIF_909_UserRegistered(t *testing.T) {
	e := newEnv(t)
	seeker := uuid.Must(uuid.NewV7())
	e.register(t, seeker, "budi@example.com", "seeker")

	if got := e.store.ContactEmail(seeker); got != "budi@example.com" {
		t.Fatalf("contact = %q", got)
	}
	ns := e.store.NotificationsOf(seeker)
	if len(ns) != 1 || ns[0].Type != domain.TypeSystem || ns[0].Data["kind"] != "welcome" ||
		ns[0].Channel != domain.ChannelBoth || ns[0].IsRead || ns[0].SentAt == nil {
		t.Fatalf("notifications = %+v", ns)
	}
	emails := e.store.Emails()
	if len(emails) != 1 || emails[0].Recipient != "budi@example.com" || emails[0].Template != mail.TemplateWelcome ||
		emails[0].Status != domain.EmailQueued || emails[0].Subject == "" {
		t.Fatalf("emails = %+v", emails)
	}

	admin := uuid.Must(uuid.NewV7())
	e.register(t, admin, "admin@example.com", "admin")
	if e.store.ContactEmail(admin) != "admin@example.com" || len(e.store.NotificationsOf(admin)) != 0 || len(e.store.Emails()) != 1 {
		t.Fatal("an admin account gets the contact only")
	}
}

// TC-NOTIF-901: a verification decision notifies the organization owner
// in-app (type organization_verified) and by email; without a contact the
// notification is in-app only.
func TestTC_NOTIF_901_OrganizationVerification(t *testing.T) {
	e := newEnv(t)
	owner := uuid.Must(uuid.NewV7())
	e.register(t, owner, "owner@example.com", "employer")
	e.verification(t, owner, "verified", nil)

	ns := e.store.NotificationsOf(owner)
	if len(ns) != 2 {
		t.Fatalf("notifications = %+v", ns)
	}
	n := ns[1]
	if n.Type != domain.TypeOrganizationVerified || n.Data["kind"] != "organization_verified" ||
		n.Data["status"] != "verified" || n.Data["organization_type"] != "company" || n.Channel != domain.ChannelBoth {
		t.Fatalf("notification = %+v", n)
	}
	if em := e.store.Emails(); len(em) != 2 || em[1].Template != mail.TemplateOrganizationVerified {
		t.Fatalf("emails = %+v", em)
	}

	reason := "Dokumen tidak lengkap"
	stranger := uuid.Must(uuid.NewV7())
	e.verification(t, stranger, "rejected", &reason)
	ns = e.store.NotificationsOf(stranger)
	if len(ns) != 1 || ns[0].Data["kind"] != "organization_rejected" || ns[0].Data["reason"] != reason ||
		ns[0].Channel != domain.ChannelInApp {
		t.Fatalf("notifications without contact = %+v", ns)
	}
	if len(e.store.Emails()) != 2 {
		t.Fatal("no email without a contact")
	}
}

// TC-NOTIF-907: an opted-out type creates neither the notification nor
// the email; the master email switch keeps the in-app notification only.
func TestTC_NOTIF_907_OptOutIsRespected(t *testing.T) {
	e := newEnv(t)
	quiet := uuid.Must(uuid.NewV7())
	off := false
	if _, err := e.svc.UpdatePreferences(t.Context(), quiet, domain.PreferencesPatch{System: &off}); err != nil {
		t.Fatal(err)
	}
	e.register(t, quiet, "quiet@example.com", "seeker")
	if len(e.store.NotificationsOf(quiet)) != 0 || len(e.store.Emails()) != 0 {
		t.Fatal("system opt-out must suppress the welcome notification and email")
	}

	noMail := uuid.Must(uuid.NewV7())
	if _, err := e.svc.UpdatePreferences(t.Context(), noMail, domain.PreferencesPatch{EmailNotifications: &off}); err != nil {
		t.Fatal(err)
	}
	e.register(t, noMail, "nomail@example.com", "employer")
	e.verification(t, noMail, "verified", nil)
	ns := e.store.NotificationsOf(noMail)
	if len(ns) != 2 || ns[0].Channel != domain.ChannelInApp || ns[1].Channel != domain.ChannelInApp {
		t.Fatalf("notifications = %+v", ns)
	}
	if len(e.store.Emails()) != 0 {
		t.Fatal("email_notifications=false must suppress every event email")
	}

	p, err := e.svc.Preferences(t.Context(), noMail)
	if err != nil || p.EmailNotifications || !p.System {
		t.Fatalf("preferences = %+v, %v", p, err)
	}
	p, err = e.svc.Preferences(t.Context(), uuid.Must(uuid.NewV7()))
	if err != nil || p != domain.DefaultPreferences() {
		t.Fatalf("a missing row means defaults, got %+v, %v", p, err)
	}
}

// TC-NOTIF-906, TC-NOTIF-908: the worker sends a queued email and logs
// the provider message ID.
func TestTC_NOTIF_906_DeliverQueuedEmail(t *testing.T) {
	e := newEnv(t)
	e.register(t, uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")
	e.mailer.IDs = []string{"<brevo-1@smtp-relay>"}

	n, err := e.svc.DeliverDueEmails(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("delivered = %d, %v", n, err)
	}
	em := e.store.Emails()[0]
	if em.Status != domain.EmailSent || em.ProviderMessageID == nil || *em.ProviderMessageID != "<brevo-1@smtp-relay>" ||
		em.SentAt == nil || em.Attempts != 1 {
		t.Fatalf("log = %+v", em)
	}
	sent := e.mailer.Sent
	if len(sent) != 1 || sent[0].To != "budi@example.com" || sent[0].From != "FINDME <no-reply@findme.test>" ||
		sent[0].Subject != em.Subject || !strings.Contains(sent[0].HTML, "https://findme.test") || sent[0].Text == "" {
		t.Fatalf("sent = %+v", sent)
	}
	if n, _ := e.svc.DeliverDueEmails(t.Context()); n != 0 {
		t.Fatal("a sent email is not sent again")
	}
}

// TC-NOTIF-906: a provider failure is logged and retried with backoff
// (30 s, 2 min, 10 min); the email fails after 4 attempts (NFR-403).
func TestTC_NOTIF_906_ProviderFailureRetriedWithBackoff(t *testing.T) {
	e := newEnv(t)
	e.register(t, uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")
	e.mailer.Errs = []error{errors.New("brevo: 503"), errors.New("brevo: 503")}
	e.mailer.IDs = []string{"", "", "<ok@relay>"}
	start := e.now

	if _, err := e.svc.DeliverDueEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	em := e.store.Emails()[0]
	if em.Status != domain.EmailQueued || em.Attempts != 1 || em.Error == nil || !strings.Contains(*em.Error, "503") ||
		!em.NextAttemptAt.Equal(start.Add(30*time.Second)) {
		t.Fatalf("after 1st failure = %+v", em)
	}
	e.now = start.Add(10 * time.Second)
	if n, _ := e.svc.DeliverDueEmails(t.Context()); n != 0 {
		t.Fatal("retried before the backoff elapsed")
	}
	e.now = start.Add(31 * time.Second)
	if _, err := e.svc.DeliverDueEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	em = e.store.Emails()[0]
	if em.Attempts != 2 || !em.NextAttemptAt.Equal(e.now.Add(2*time.Minute)) {
		t.Fatalf("after 2nd failure = %+v", em)
	}
	e.now = e.now.Add(2 * time.Minute)
	if _, err := e.svc.DeliverDueEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	if em = e.store.Emails()[0]; em.Status != domain.EmailSent || em.Attempts != 3 {
		t.Fatalf("after recovery = %+v", em)
	}

	e2 := newEnv(t)
	e2.register(t, uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")
	e2.mailer.Always = errors.New("brevo: 502")
	for range notify.MaxEmailAttempts {
		if _, err := e2.svc.DeliverDueEmails(t.Context()); err != nil {
			t.Fatal(err)
		}
		e2.now = e2.now.Add(time.Hour)
	}
	if em = e2.store.Emails()[0]; em.Status != domain.EmailFailed || em.Attempts != notify.MaxEmailAttempts || em.Error == nil {
		t.Fatalf("exhausted = %+v", em)
	}
	if n, _ := e2.svc.DeliverDueEmails(t.Context()); n != 0 || len(e2.mailer.Sent) != 0 {
		t.Fatal("a failed email is final")
	}

	e3 := newEnv(t)
	e3.register(t, uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")
	e3.mailer.Always = errors.Join(mail.ErrPermanent, errors.New("brevo: 400 invalid email"))
	if _, err := e3.svc.DeliverDueEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	if em = e3.store.Emails()[0]; em.Status != domain.EmailFailed || em.Attempts != 1 {
		t.Fatalf("permanent = %+v", em)
	}
}

// TC-NOTIF-902, TC-NOTIF-903, TC-NOTIF-904, TC-NOTIF-905: list with
// filters and unread count, mark read, mark all read and delete, scoped to
// the caller.
func TestTC_NOTIF_902_905_InboxActions(t *testing.T) {
	e := newEnv(t)
	me, other := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	e.register(t, me, "me@example.com", "employer")
	e.verification(t, me, "verified", nil)
	e.register(t, other, "other@example.com", "employer")
	ctx := t.Context()

	page, err := e.svc.List(ctx, me, notify.ListQuery{Page: 1, PerPage: 20})
	if err != nil || len(page.Items) != 2 || page.Total != 2 || page.Unread != 2 {
		t.Fatalf("list = %+v, %v", page, err)
	}
	if page.Items[0].Type != domain.TypeOrganizationVerified {
		t.Fatal("newest first")
	}
	sys := domain.TypeSystem
	page, _ = e.svc.List(ctx, me, notify.ListQuery{Type: &sys, Page: 1, PerPage: 20})
	if len(page.Items) != 1 || page.Total != 1 || page.Unread != 2 {
		t.Fatalf("type filter = %+v", page)
	}
	page, _ = e.svc.List(ctx, me, notify.ListQuery{Page: 2, PerPage: 1})
	if len(page.Items) != 1 || page.Items[0].Type != domain.TypeSystem || page.Total != 2 {
		t.Fatalf("page 2 = %+v", page)
	}

	mine := e.store.NotificationsOf(me)[0]
	theirs := e.store.NotificationsOf(other)[0]
	if _, err := e.svc.MarkRead(ctx, me, theirs.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("marking another user's notification = %v", err)
	}
	n, err := e.svc.MarkRead(ctx, me, mine.ID)
	if err != nil || !n.IsRead || n.ReadAt == nil {
		t.Fatalf("read = %+v, %v", n, err)
	}
	again, err := e.svc.MarkRead(ctx, me, mine.ID)
	if err != nil || !again.ReadAt.Equal(*n.ReadAt) {
		t.Fatal("mark read is idempotent")
	}
	read := true
	page, _ = e.svc.List(ctx, me, notify.ListQuery{IsRead: &read, Page: 1, PerPage: 20})
	if len(page.Items) != 1 || page.Unread != 1 {
		t.Fatalf("is_read filter = %+v", page)
	}

	if c, err := e.svc.MarkAllRead(ctx, me); err != nil || c != 1 {
		t.Fatalf("read-all = %d, %v", c, err)
	}
	if page, _ = e.svc.List(ctx, other, notify.ListQuery{Page: 1, PerPage: 20}); page.Unread != 1 {
		t.Fatal("read-all must not touch other users")
	}

	if err := e.svc.Delete(ctx, me, theirs.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleting another user's notification = %v", err)
	}
	if err := e.svc.Delete(ctx, me, mine.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Delete(ctx, me, mine.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("a deleted notification is gone")
	}
	if len(e.store.NotificationsOf(other)) != 1 {
		t.Fatal("other user's notification must survive")
	}
}

// ERD §15.4: a deleted account loses its notifications, contact and
// preferences.
func TestUserDeletedErasesData(t *testing.T) {
	e := newEnv(t)
	gone := uuid.Must(uuid.NewV7())
	e.register(t, gone, "gone@example.com", "seeker")
	off := false
	if _, err := e.svc.UpdatePreferences(t.Context(), gone, domain.PreferencesPatch{Messages: &off}); err != nil {
		t.Fatal(err)
	}
	e.tx(t, func(ctx context.Context, tx notify.Tx) error { return e.svc.OnUserDeleted(ctx, tx, gone) })
	if e.store.ContactEmail(gone) != "" || len(e.store.NotificationsOf(gone)) != 0 || e.store.HasPreferences(gone) {
		t.Fatal("erasure left data behind")
	}
	// The welcome email still queued for the deleted account is never sent.
	em := e.store.Emails()[0]
	if em.Status != domain.EmailFailed || em.Error == nil || *em.Error != notify.RecipientDeletedMessage {
		t.Fatalf("queued email after erasure = %+v", em)
	}
	if n, _ := e.svc.DeliverDueEmails(t.Context()); n != 0 || len(e.mailer.Sent) != 0 {
		t.Fatal("an email was sent to a deleted account")
	}
}

// TC-NOTIF-906: a provider call that hangs is cut by the send timeout and
// retried later, so one stuck relay cannot stop the queue.
func TestTC_NOTIF_906_SendTimeout(t *testing.T) {
	e := newEnv(t)
	e.svc = notify.New(notify.Config{WebOrigin: "https://findme.test", From: "FINDME <no-reply@findme.test>", SendTimeout: 20 * time.Millisecond},
		notify.Deps{Store: e.store, Mailer: e.mailer, Clock: func() time.Time { return e.now }})
	e.register(t, uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")
	e.mailer.Hang = true
	if _, err := e.svc.DeliverDueEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	em := e.store.Emails()[0]
	if em.Status != domain.EmailQueued || em.Error == nil || !strings.Contains(*em.Error, "deadline") ||
		!em.NextAttemptAt.Equal(e.now.Add(notify.EmailBackoff[0])) {
		t.Fatalf("after a hung send = %+v", em)
	}
}

// TC-NOTIF-906: a send interrupted by a shutdown hands the email back,
// due at once, without spending an attempt.
func TestTC_NOTIF_906_ShutdownReleasesEmail(t *testing.T) {
	e := newEnv(t)
	e.register(t, uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")
	e.mailer.Hang = true
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(20*time.Millisecond, cancel)
	if _, err := e.svc.DeliverDueEmails(ctx); err != nil {
		t.Fatal(err)
	}
	em := e.store.Emails()[0]
	if em.Status != domain.EmailQueued || em.Attempts != 0 || em.Error != nil || !em.NextAttemptAt.Equal(e.now) {
		t.Fatalf("after shutdown = %+v", em)
	}
}

// TC-NOTIF-908: a long provider error is stored as valid UTF-8 of at most
// 1000 bytes (Postgres rejects invalid UTF-8 text).
func TestTC_NOTIF_908_LongErrorIsValidUTF8(t *testing.T) {
	e := newEnv(t)
	e.register(t, uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")
	e.mailer.Always = errors.New("\xff" + strings.Repeat("a", 998) + strings.Repeat("é", 50))
	if _, err := e.svc.DeliverDueEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	msg := *e.store.Emails()[0].Error
	if len(msg) > 1000 || !utf8.ValidString(msg) || !strings.HasPrefix(msg, "?"+strings.Repeat("a", 998)) {
		t.Fatalf("stored error: len %d valid %v", len(msg), utf8.ValidString(msg))
	}
}
