//go:build integration

package eventstransport_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify/notifytest"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/config"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/events"
	"github.com/Skirja/findme-jobfinding/services/notification/migrations"
)

type env struct {
	pool   *pgxpool.Pool
	store  *postgres.Store
	events *postgres.EventStore
	svc    *notify.Service
	mailer *notifytest.Mailer
	now    time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(context.Background(), dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{pool: pool, store: postgres.NewStore(pool), events: postgres.NewEventStore(pool), mailer: &notifytest.Mailer{},
		now: time.Now().UTC().Truncate(time.Microsecond)}
	e.svc = notify.New(notify.Config{WebOrigin: "https://findme.test", From: "FINDME <no-reply@findme.test>"}, notify.Deps{
		Store: e.store, Mailer: e.mailer, Clock: func() time.Time { return e.now },
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	return e
}

// deliver runs h the way natsx does: the processed_events mark and the
// side effects share one transaction, and an event already processed is
// skipped.
func (e *env) deliver(t *testing.T, consumer string, h natsx.Handler, id uuid.UUID, subject, data string) error {
	t.Helper()
	return pgx.BeginFunc(t.Context(), e.pool, func(tx pgx.Tx) error {
		fresh, err := e.events.TryMark(t.Context(), tx, consumer, id, subject)
		if err != nil || !fresh {
			return err
		}
		return h(t.Context(), tx, natsx.Event{ID: id, Type: subject, Data: []byte(data)})
	})
}

func (e *env) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

const contacts = "notification-contacts"

func registered(id uuid.UUID, email, role string) string {
	return `{"user_id":"` + id.String() + `","email":"` + email + `","full_name":"Budi","role":"` + role + `"}`
}

// TC-NOTIF-909: findme.user.registered.v1 builds the contact projection
// and the welcome notification and email; a duplicate event (same ID) is
// delivered only once; a malformed event is permanent (DLQ).
func TestTC_NOTIF_909_RegisteredConsumerIsIdempotent(t *testing.T) {
	e := newEnv(t)
	h := eventstransport.ContactsHandler(e.svc, e.store)
	user, eventID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for range 3 {
		if err := e.deliver(t, contacts, h, eventID, eventstransport.SubjectUserRegistered, registered(user, "budi@example.com", "seeker")); err != nil {
			t.Fatal(err)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1`, user); n != 1 {
		t.Fatalf("notifications = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE recipient_email = 'budi@example.com' AND status = 'queued'`); n != 1 {
		t.Fatalf("queued emails = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.recipient_contacts WHERE user_id = $1 AND source_event_id = $2`, user, eventID); n != 1 {
		t.Fatal("contact projection missing")
	}

	for _, bad := range []string{`{`, `{"user_id":"not-a-uuid","email":"a@b.c","role":"seeker"}`, `{"user_id":"` + user.String() + `","role":"seeker"}`} {
		err := e.deliver(t, contacts, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserRegistered, bad)
		if !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v, want permanent", bad, err)
		}
	}
	if err := e.deliver(t, contacts, h, uuid.Must(uuid.NewV7()), "findme.user.unknown.v1", `{}`); !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("unknown subject = %v", err)
	}
}

// TC-NOTIF-909, ERD §15.4: findme.user.deleted.v1 erases the user's
// notifications, contact and preferences.
func TestTC_NOTIF_909_DeletedConsumerErases(t *testing.T) {
	e := newEnv(t)
	h := eventstransport.ContactsHandler(e.svc, e.store)
	user := uuid.Must(uuid.NewV7())
	if err := e.deliver(t, contacts, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserRegistered, registered(user, "gone@example.com", "seeker")); err != nil {
		t.Fatal(err)
	}
	off := false
	if _, err := e.svc.UpdatePreferences(t.Context(), user, domain.PreferencesPatch{Messages: &off}); err != nil {
		t.Fatal(err)
	}
	data := `{"user_id":"` + user.String() + `","role":"seeker","deleted_by":"self","deleted_at":"2026-11-10T08:00:00Z"}`
	if err := e.deliver(t, contacts, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserDeleted, data); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"notifications", "recipient_contacts", "notification_preferences"} {
		if n := e.count(t, `SELECT count(*) FROM notification.`+table+` WHERE user_id = $1`, user); n != 0 {
			t.Fatalf("%s still has %d rows", table, n)
		}
	} // The welcome email still queued for the deleted account is cancelled.
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE recipient_email = 'gone@example.com' AND status = 'failed' AND error_message = $1`,
		notify.RecipientDeletedMessage); n != 1 {
		t.Fatalf("cancelled emails = %d", n)
	}
	if n, _ := e.svc.DeliverDueEmails(t.Context()); n != 0 || len(e.mailer.Sent) != 0 {
		t.Fatal("an email was sent to a deleted account")
	}
}

// ERD §15.4: a registration redelivered after the account's deletion (out
// of order on redelivery) re-creates nothing, and neither does a later
// verification decision for that owner.
func TestTC_NOTIF_909_LateEventsAfterDeletion(t *testing.T) {
	e := newEnv(t)
	h := eventstransport.ContactsHandler(e.svc, e.store)
	user := uuid.Must(uuid.NewV7())
	deleted := `{"user_id":"` + user.String() + `","role":"employer","deleted_by":"self","deleted_at":"2026-11-10T08:00:00Z"}`
	if err := e.deliver(t, contacts, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserDeleted, deleted); err != nil {
		t.Fatal(err)
	}
	if err := e.deliver(t, contacts, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserRegistered, registered(user, "late@example.com", "employer")); err != nil {
		t.Fatal(err)
	}
	verification := `{"organization_id":"` + uuid.Must(uuid.NewV7()).String() + `","type":"company","owner_user_id":"` + user.String() +
		`","status":"verified","reason":null,"reviewed_at":"2026-11-10T08:00:00Z"}`
	if err := e.deliver(t, eventstransport.OrganizationVerificationConsumer.Durable, eventstransport.OrganizationVerificationHandler(e.svc, e.store),
		uuid.Must(uuid.NewV7()), eventstransport.SubjectOrganizationVerificationUpdated, verification); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"notifications", "recipient_contacts"} {
		if n := e.count(t, `SELECT count(*) FROM notification.`+table+` WHERE user_id = $1`, user); n != 0 {
			t.Fatalf("%s re-created: %d rows", table, n)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs`); n != 0 {
		t.Fatalf("emails queued for an erased account: %d", n)
	}
}

// FR-908: an email cancelled by an erasure while its send was in flight is
// logged as sent once the provider accepted it.
func TestTC_NOTIF_908_SentAfterCancelIsLoggedSent(t *testing.T) {
	e := newEnv(t)
	if err := e.deliver(t, contacts, eventstransport.ContactsHandler(e.svc, e.store), uuid.Must(uuid.NewV7()),
		eventstransport.SubjectUserRegistered, registered(uuid.Must(uuid.NewV7()), "race@example.com", "seeker")); err != nil {
		t.Fatal(err)
	}
	var id uuid.UUID
	if err := e.pool.QueryRow(t.Context(), `UPDATE notification.email_logs SET status = 'failed', error_message = $1 RETURNING id`,
		notify.RecipientDeletedMessage).Scan(&id); err != nil {
		t.Fatal(err)
	}
	pid := "<late@relay>"
	if err := e.store.MarkEmailSent(t.Context(), id, &pid, e.now); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := e.pool.QueryRow(t.Context(), `SELECT status FROM notification.email_logs WHERE id = $1`, id).Scan(&status); err != nil || status != "sent" {
		t.Fatalf("status = %q, %v", status, err)
	}
}

// TC-NOTIF-906: an email claimed again after its last attempt was cut off
// (crash or timeout past the lease) is failed without another send.
func TestTC_NOTIF_906_AttemptsExhaustedAfterLease(t *testing.T) {
	e := newEnv(t)
	if err := e.deliver(t, contacts, eventstransport.ContactsHandler(e.svc, e.store), uuid.Must(uuid.NewV7()),
		eventstransport.SubjectUserRegistered, registered(uuid.Must(uuid.NewV7()), "late@example.com", "seeker")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(t.Context(), `UPDATE notification.email_logs SET attempt_count = $1`, notify.MaxEmailAttempts); err != nil {
		t.Fatal(err)
	}
	if n, err := e.svc.DeliverDueEmails(t.Context()); err != nil || n != 1 {
		t.Fatalf("deliver = %d, %v", n, err)
	}
	var status string
	if err := e.pool.QueryRow(t.Context(), `SELECT status FROM notification.email_logs`).Scan(&status); err != nil || status != "failed" {
		t.Fatalf("status = %q, %v", status, err)
	}
	if len(e.mailer.Sent) != 0 {
		t.Fatal("sent beyond MaxEmailAttempts")
	}
}

// TC-NOTIF-901, TC-NOTIF-909: findme.organization.verification_updated.v1
// notifies the owner (organization_verified) exactly once.
func TestTC_NOTIF_901_VerificationConsumer(t *testing.T) {
	e := newEnv(t)
	owner := uuid.Must(uuid.NewV7())
	if err := e.deliver(t, contacts, eventstransport.ContactsHandler(e.svc, e.store), uuid.Must(uuid.NewV7()),
		eventstransport.SubjectUserRegistered, registered(owner, "owner@example.com", "campus")); err != nil {
		t.Fatal(err)
	}
	h := eventstransport.OrganizationVerificationHandler(e.svc, e.store)
	id := uuid.Must(uuid.NewV7())
	data := `{"organization_id":"` + uuid.Must(uuid.NewV7()).String() + `","type":"campus","owner_user_id":"` + owner.String() +
		`","status":"rejected","reason":"NIM tidak valid","reviewed_at":"2026-11-10T08:00:00Z"}`
	for range 2 {
		if err := e.deliver(t, eventstransport.OrganizationVerificationConsumer.Durable, h, id, eventstransport.SubjectOrganizationVerificationUpdated, data); err != nil {
			t.Fatal(err)
		}
	}
	var kind, reason, channel string
	err := e.pool.QueryRow(t.Context(), `SELECT data->>'kind', data->>'reason', channel FROM notification.notifications
		WHERE user_id = $1 AND type = 'organization_verified'`, owner).Scan(&kind, &reason, &channel)
	if err != nil || kind != "organization_rejected" || reason != "NIM tidak valid" || channel != "both" {
		t.Fatalf("notification = %q %q %q, %v", kind, reason, channel, err)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE template_name = $1`, mail.TemplateOrganizationRejected); n != 1 {
		t.Fatalf("rejection emails = %d", n)
	}
	bad := `{"organization_id":"x","type":"campus","owner_user_id":"` + owner.String() + `","status":"maybe","reason":null,"reviewed_at":"2026-11-10T08:00:00Z"}`
	if err := e.deliver(t, eventstransport.OrganizationVerificationConsumer.Durable, h, uuid.Must(uuid.NewV7()),
		eventstransport.SubjectOrganizationVerificationUpdated, bad); !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("malformed = %v", err)
	}
}

// TC-NOTIF-906, TC-NOTIF-908: over Postgres, the worker claims a queued
// email once, logs a provider failure with its backoff, then logs the
// provider message ID on success.
func TestTC_NOTIF_908_EmailLogOverPostgres(t *testing.T) {
	e := newEnv(t)
	if err := e.deliver(t, contacts, eventstransport.ContactsHandler(e.svc, e.store), uuid.Must(uuid.NewV7()),
		eventstransport.SubjectUserRegistered, registered(uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")); err != nil {
		t.Fatal(err)
	}
	e.mailer.Errs = []error{errors.New("brevo: 503")}
	e.mailer.IDs = []string{"", "<id-1@relay>"}
	if n, err := e.svc.DeliverDueEmails(t.Context()); err != nil || n != 1 {
		t.Fatalf("deliver = %d, %v", n, err)
	}
	var status, errMsg string
	var attempts int
	var next time.Time
	err := e.pool.QueryRow(t.Context(), `SELECT status, error_message, attempt_count, next_attempt_at FROM notification.email_logs`).
		Scan(&status, &errMsg, &attempts, &next)
	if err != nil || status != "queued" || errMsg != "brevo: 503" || attempts != 1 || !next.Equal(e.now.Add(notify.EmailBackoff[0])) {
		t.Fatalf("after failure = %s %q %d %v, %v", status, errMsg, attempts, next, err)
	}
	if n, _ := e.svc.DeliverDueEmails(t.Context()); n != 0 {
		t.Fatal("claimed before its backoff")
	}
	e.now = e.now.Add(notify.EmailBackoff[0])
	if n, err := e.svc.DeliverDueEmails(t.Context()); err != nil || n != 1 {
		t.Fatalf("retry = %d, %v", n, err)
	}
	var provider string
	var sentAt *time.Time
	err = e.pool.QueryRow(t.Context(), `SELECT status, provider_message_id, sent_at, attempt_count FROM notification.email_logs`).
		Scan(&status, &provider, &sentAt, &attempts)
	if err != nil || status != "sent" || provider != "<id-1@relay>" || sentAt == nil || attempts != 2 {
		t.Fatalf("after success = %s %q %v %d, %v", status, provider, sentAt, attempts, err)
	}
}

// ERD §15.3: notifications older than 180 days and email logs older than
// 90 days are hard-deleted.
func TestRetention(t *testing.T) {
	e := newEnv(t)
	user := uuid.Must(uuid.NewV7())
	if err := e.deliver(t, contacts, eventstransport.ContactsHandler(e.svc, e.store), uuid.Must(uuid.NewV7()),
		eventstransport.SubjectUserRegistered, registered(user, "old@example.com", "seeker")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(t.Context(), `UPDATE notification.notifications SET created_at = now() - interval '181 days'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(t.Context(), `UPDATE notification.email_logs SET created_at = now() - interval '91 days'`); err != nil {
		t.Fatal(err)
	}
	e.now = time.Now()
	if err := e.svc.PurgeExpired(t.Context()); err != nil {
		t.Fatal(err)
	}
	if e.count(t, `SELECT count(*) FROM notification.notifications`) != 0 || e.count(t, `SELECT count(*) FROM notification.email_logs`) != 0 {
		t.Fatal("expired rows were kept")
	}
}

// TC-PAY-516, TC-PAY-515, TC-PAY-514: Payment's events notify the billing
// contact in-app and by email, once per event; malformed data is permanent.
func TestTC_PAY_516_PaymentConsumer(t *testing.T) {
	e := newEnv(t)
	contactsH := eventstransport.ContactsHandler(e.svc, e.store)
	h := eventstransport.PaymentHandler(e.svc, e.store)
	owner := uuid.Must(uuid.NewV7())
	if err := e.deliver(t, contacts, contactsH, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserRegistered, registered(owner, "owner@example.com", "employer")); err != nil {
		t.Fatal(err)
	}
	const consumer = "notification-payment"
	org := uuid.NewString()
	completed := `{"invoice_id":"` + uuid.NewString() + `","invoice_number":"INV-2026-000001","organization_id":"` + org +
		`","billing_contact_user_id":"` + owner.String() + `","amount_idr":999000,"purpose":"subscription","plan_name":"Pro","quantity":null,"paid_at":"2026-11-10T08:00:00Z"}`
	id := uuid.Must(uuid.NewV7())
	for range 2 {
		if err := e.deliver(t, consumer, h, id, eventstransport.SubjectPaymentCompleted, completed); err != nil {
			t.Fatal(err)
		}
	}
	credits := `{"invoice_id":"` + uuid.NewString() + `","invoice_number":"INV-2026-000002","organization_id":"` + org +
		`","billing_contact_user_id":"` + owner.String() + `","amount_idr":297000,"purpose":"post_purchase","plan_name":null,"quantity":3,"paid_at":"2026-11-10T08:00:00Z"}`
	expiring := `{"subscription_id":"` + uuid.NewString() + `","organization_id":"` + org + `","billing_contact_user_id":"` + owner.String() +
		`","plan_name":"Pro","trial":false,"end_date":"2026-11-17"}`
	expired := `{"subscription_id":"` + uuid.NewString() + `","organization_id":"` + org + `","billing_contact_user_id":"` + owner.String() +
		`","plan_name":"Pro","trial":true,"reason":"expired","expired_at":"2026-11-18T00:00:00Z"}`
	for subject, data := range map[string]string{
		eventstransport.SubjectPaymentCompleted:     credits,
		eventstransport.SubjectSubscriptionExpiring: expiring,
		eventstransport.SubjectSubscriptionExpired:  expired,
	} {
		if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), subject, data); err != nil {
			t.Fatalf("%s: %v", subject, err)
		}
	}
	// A plan replaced by a newly paid one notifies nobody.
	replaced := `{"subscription_id":"` + uuid.NewString() + `","organization_id":"` + org + `","billing_contact_user_id":"` + owner.String() +
		`","plan_name":"Starter","trial":false,"reason":"replaced","expired_at":"2026-11-18T00:00:00Z"}`
	if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectSubscriptionExpired, replaced); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND type = 'payment'`, owner); n != 4 {
		t.Fatalf("payment notifications = %d, want 4", n)
	}
	for _, tpl := range []string{mail.TemplatePaymentCompleted, mail.TemplateSubscriptionExpiring, mail.TemplateSubscriptionExpired} {
		if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE template_name = $1 AND recipient_email = 'owner@example.com'`, tpl); n < 1 {
			t.Fatalf("no %s email", tpl)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND data->>'kind' = 'payment_completed'`, owner); n != 2 {
		t.Fatalf("payment_completed kinds = %d", n)
	}
	for _, bad := range []string{`{`, `{"invoice_id":"` + uuid.NewString() + `","purpose":"subscription"}`} {
		if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectPaymentCompleted, bad); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v", bad, err)
		}
	}
	if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectSubscriptionExpiring, `{"subscription_id":"`+uuid.NewString()+`","billing_contact_user_id":"`+owner.String()+`","plan_name":"Pro","end_date":"soon"}`); !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("bad end_date = %v", err)
	}
	if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), "findme.payment.unknown.v1", `{}`); !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("unknown subject = %v", err)
	}
}
