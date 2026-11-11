package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// SubjectMessageUnread tells a user a chat message has been unread for an
// hour (API.md §14, FR-413, ADR-0023 §14). Chat decides when; Notification
// only delivers.
const SubjectMessageUnread = "findme.message.unread.v1"

// MessageUnreadConsumer reads Chat's stream (S11).
var MessageUnreadConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_CHAT",
	Durable:  "notification-messages",
	Subjects: []string{SubjectMessageUnread},
}

type messageUnreadData struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	MessageID      uuid.UUID `json:"message_id"`
	SenderID       uuid.UUID `json:"sender_id"`
	RecipientID    uuid.UUID `json:"recipient_id"`
	SenderName     *string   `json:"sender_name"`
	SentAt         time.Time `json:"sent_at"`
}

// messageUnread builds the recipient's message notification and email.
func messageUnread(raw []byte) (notify.Request, error) {
	var d messageUnreadData
	if err := json.Unmarshal(raw, &d); err != nil || d.ConversationID == uuid.Nil || d.MessageID == uuid.Nil ||
		d.SenderID == uuid.Nil || d.RecipientID == uuid.Nil || d.SentAt.IsZero() ||
		(d.SenderName != nil && !validName(*d.SenderName)) {
		return notify.Request{}, malformed(SubjectMessageUnread)
	}
	body := "Ada pesan yang belum kamu baca selama lebih dari satu jam."
	email := map[string]string{"conversation_id": d.ConversationID.String()}
	data := map[string]any{
		"kind": "message_unread", "conversation_id": d.ConversationID.String(), "message_id": d.MessageID.String(),
		"sender_id": d.SenderID.String(),
	}
	if d.SenderName != nil {
		body = *d.SenderName + " mengirim pesan yang belum kamu baca selama lebih dari satu jam."
		email["sender_name"] = *d.SenderName
		data["sender_name"] = *d.SenderName
	}
	return notify.Request{
		UserID: d.RecipientID, Type: domain.TypeMessage,
		Title: "Pesan belum dibaca", Body: &body, Data: data,
		Email: &notify.EmailRequest{Template: mail.TemplateMessageUnread, Data: email},
	}, nil
}

// MessageUnreadHandler dispatches an unread-message notice in the
// consumer's transaction. The messages preference (FR-907) applies in
// Dispatch. Malformed data is permanent (DLQ).
func MessageUnreadHandler(svc *notify.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		if ev.Type != SubjectMessageUnread {
			return fmt.Errorf("%w: unexpected subject %q", natsx.ErrPermanent, ev.Type)
		}
		r, err := messageUnread(ev.Data)
		if err != nil {
			return err
		}
		return svc.Dispatch(ctx, store.Bind(tx), r)
	}
}
