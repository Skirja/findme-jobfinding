package notify_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// TC-NOTIF-908: a transactional email is logged as given, with an ID and a
// creation time filled in.
func TestTC_NOTIF_908_RecordEmail(t *testing.T) {
	e := newEnv(t)
	pid := "<p@relay>"
	if err := e.svc.RecordEmail(t.Context(), domain.EmailLog{
		Recipient: "hr@tech.id", Subject: "Join", Template: "member_invite", Status: domain.EmailSent, ProviderMessageID: &pid, Attempts: 1,
	}); err != nil {
		t.Fatal(err)
	}
	got := e.store.Emails()
	if len(got) != 1 || got[0].ID == uuid.Nil || !got[0].CreatedAt.Equal(e.now) || got[0].Status != domain.EmailSent || *got[0].ProviderMessageID != pid {
		t.Fatalf("logged = %+v", got)
	}
}

// ERD §15.3: the purge removes notifications older than 180 days and email
// logs older than 90 days, and keeps newer rows.
func TestPurgeExpired(t *testing.T) {
	e := newEnv(t)
	e.register(t, uuid.Must(uuid.NewV7()), "old@example.com", "seeker")
	e.now = e.now.Add(100 * 24 * time.Hour)
	if err := e.svc.PurgeExpired(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(e.store.Emails()) != 0 {
		t.Fatal("an email log older than 90 days was kept")
	}
	if len(e.store.NotificationsOfAll()) != 1 {
		t.Fatal("a notification younger than 180 days was purged")
	}
	e.now = e.now.Add(81 * 24 * time.Hour)
	if err := e.svc.PurgeExpired(t.Context()); err != nil || len(e.store.NotificationsOfAll()) != 0 {
		t.Fatalf("notification older than 180 days kept, %v", err)
	}
}

// FR-902: the list defaults to page 1 of 20 and caps per_page at 100; the
// unread-only list reports the unread count as its total.
func TestListDefaults(t *testing.T) {
	e := newEnv(t)
	me := uuid.Must(uuid.NewV7())
	e.register(t, me, "me@example.com", "employer")
	page, err := e.svc.List(t.Context(), me, notify.ListQuery{Page: 0, PerPage: 0})
	if err != nil || page.Page != 1 || page.PerPage != notify.DefaultPerPage || page.Total != 1 {
		t.Fatalf("defaults = %+v, %v", page, err)
	}
	unread := false
	page, _ = e.svc.List(t.Context(), me, notify.ListQuery{IsRead: &unread, Page: 1, PerPage: 500})
	if page.PerPage != notify.MaxPerPage || page.Total != 1 || page.Unread != 1 {
		t.Fatalf("unread page = %+v", page)
	}
}

// FR-909: a request with an unknown type is rejected, nothing is stored.
func TestDispatchRejectsUnknownType(t *testing.T) {
	e := newEnv(t)
	err := e.store.InTx(t.Context(), func(ctx context.Context, tx notify.Tx) error {
		return e.svc.Dispatch(ctx, tx, notify.Request{UserID: uuid.Must(uuid.NewV7()), Type: "welcome", Title: "x"})
	})
	if err == nil || len(e.store.NotificationsOfAll()) != 0 {
		t.Fatalf("err = %v", err)
	}
}

// TC-NOTIF-906: the background worker delivers the queue and stops with
// its context; the retention loop runs and stops the same way.
func TestRunLoops(t *testing.T) {
	e := newEnv(t)
	e.register(t, uuid.Must(uuid.NewV7()), "budi@example.com", "seeker")
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 2)
	go func() { done <- notify.RunEmailWorker(ctx, e.svc, 5*time.Millisecond) }()
	go func() { done <- notify.RunRetention(ctx, e.svc, 5*time.Millisecond) }()
	deadline := time.Now().Add(2 * time.Second)
	for e.store.Emails()[0].Status != domain.EmailSent {
		if time.Now().After(deadline) {
			t.Fatal("the worker did not deliver the queued email")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	for range 2 {
		if err := <-done; err != nil {
			t.Fatalf("loop returned %v", err)
		}
	}
}

// ERD §15.4: events that arrive after the account's deletion (a redelivered
// registration, a verification decision) re-create nothing; the tombstone
// expires after ErasedRetention.
func TestErasedUserIsNotRecreated(t *testing.T) {
	e := newEnv(t)
	gone := uuid.Must(uuid.NewV7())
	e.tx(t, func(ctx context.Context, tx notify.Tx) error { return e.svc.OnUserDeleted(ctx, tx, gone) })
	e.register(t, gone, "gone@example.com", "employer")
	e.verification(t, gone, "verified", nil)
	if e.store.ContactEmail(gone) != "" || len(e.store.NotificationsOf(gone)) != 0 || len(e.store.Emails()) != 0 {
		t.Fatal("a late event re-created data of an erased account")
	}
	e.now = e.now.Add(notify.ErasedRetention + time.Hour)
	if err := e.svc.PurgeExpired(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.register(t, gone, "gone@example.com", "employer")
	if e.store.ContactEmail(gone) != "gone@example.com" {
		t.Fatal("the tombstone outlived its retention")
	}
}
