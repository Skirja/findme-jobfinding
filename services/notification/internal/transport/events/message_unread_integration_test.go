//go:build integration

package eventstransport_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/events"
)

func unreadEvent(conv, recipient uuid.UUID, sender string) string {
	return `{"conversation_id":"` + conv.String() + `","message_id":"` + uuid.NewString() + `","sender_id":"` + uuid.NewString() +
		`","recipient_id":"` + recipient.String() + `","sender_name":` + sender + `,"sent_at":"2026-11-11T08:00:00Z"}`
}

// TC-CHAT-413: findme.message.unread.v1 gives the recipient one message
// notification and one email per event, linking the conversation; the
// messages preference turns both off; malformed data is permanent.
func TestTC_CHAT_413_MessageUnreadConsumer(t *testing.T) {
	e := newEnv(t)
	contactsH := eventstransport.ContactsHandler(e.svc, e.store)
	reader, quiet := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for id, email := range map[uuid.UUID]string{reader: "budi@example.com", quiet: "sari@example.com"} {
		if err := e.deliver(t, contacts, contactsH, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserRegistered, registered(id, email, "seeker")); err != nil {
			t.Fatal(err)
		}
	}
	if eventstransport.MessageUnreadConsumer.Stream != "FINDME_CHAT" {
		t.Fatalf("stream = %s", eventstransport.MessageUnreadConsumer.Stream)
	}
	h := eventstransport.MessageUnreadHandler(e.svc, e.store)
	consumer := eventstransport.MessageUnreadConsumer.Durable
	conv := uuid.Must(uuid.NewV7())
	id := uuid.Must(uuid.NewV7())
	ev := unreadEvent(conv, reader, `"HR Budi"`)
	for range 2 {
		if err := e.deliver(t, consumer, h, id, eventstransport.SubjectMessageUnread, ev); err != nil {
			t.Fatal(err)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND type = 'message'
		AND data->>'kind' = 'message_unread' AND data->>'conversation_id' = $2 AND data->>'sender_name' = 'HR Budi'`, reader, conv.String()); n != 1 {
		t.Fatalf("notifications = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE template_name = $1 AND recipient_email = 'budi@example.com'`, mail.TemplateMessageUnread); n != 1 {
		t.Fatalf("emails = %d, want 1", n)
	}
	// Without a sender name the generic wording is used.
	if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectMessageUnread, unreadEvent(conv, reader, "null")); err != nil {
		t.Fatal(err)
	}
	off := false
	if _, err := e.svc.UpdatePreferences(t.Context(), quiet, domain.PreferencesPatch{Messages: &off}); err != nil {
		t.Fatal(err)
	}
	if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectMessageUnread, unreadEvent(conv, quiet, `"X"`)); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND type = 'message'`, quiet); n != 0 {
		t.Fatalf("quiet notifications = %d", n)
	}
	for _, bad := range []string{`{`, `{"conversation_id":"` + conv.String() + `"}`, unreadEvent(conv, reader, `""`)} {
		if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectMessageUnread, bad); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v", bad, err)
		}
	}
}
