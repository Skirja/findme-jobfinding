package chat

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
)

// SubjectMessageUnread is the unread-message event (API.md §14, FR-413).
const SubjectMessageUnread = "findme.message.unread.v1"

// unreadBatchSize bounds one sweep.
const unreadBatchSize = 500

// unreadEvent is the data of findme.message.unread.v1.
type unreadEvent struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	MessageID      uuid.UUID `json:"message_id"`
	SenderID       uuid.UUID `json:"sender_id"`
	RecipientID    uuid.UUID `json:"recipient_id"`
	SenderName     *string   `json:"sender_name"`
	SentAt         time.Time `json:"sent_at"`
}

// SweepUnread emits one findme.message.unread.v1 per conversation and
// recipient for messages unread for UnreadAfter (and sent within
// UnreadWindow), and marks them notified so a burst is mailed once
// (FR-413, ADR-0023 §14). It returns the number of events.
func (s *Service) SweepUnread(ctx context.Context) (int, error) {
	now := s.now()
	before, after := now.Add(-s.cfg.UnreadAfter), now.Add(-s.cfg.UnreadWindow)
	// Sender names are read before the transaction, so no gRPC call runs
	// while the due messages are locked.
	peek, err := s.d.Store.UnreadDue(ctx, before, after, unreadBatchSize)
	if err != nil || len(peek) == 0 {
		return 0, err
	}
	senders := make([]uuid.UUID, 0, len(peek))
	for _, b := range peek {
		senders = append(senders, b.SenderID)
	}
	names, err := s.d.Directory.Users(ctx, senders)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "chat: sender names unavailable for unread email", "error", err)
	}
	n := 0
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		batches, err := tx.UnreadDue(ctx, before, after, unreadBatchSize)
		if err != nil || len(batches) == 0 {
			return err
		}
		var ids []uuid.UUID
		for _, b := range batches {
			ev := unreadEvent{
				ConversationID: b.ConversationID, MessageID: b.MessageID, SenderID: b.SenderID,
				RecipientID: b.RecipientID, SentAt: b.SentAt,
			}
			if u, ok := names[b.SenderID]; ok && u.FullName != "" {
				name := u.FullName
				ev.SenderName = &name
			}
			if err := tx.AddEvent(ctx, outbox.Event{
				Subject: SubjectMessageUnread, AggregateType: "conversation", AggregateID: b.ConversationID, Data: ev,
			}); err != nil {
				return err
			}
			ids = append(ids, b.MessageIDs...)
		}
		n = len(batches)
		return tx.MarkNotified(ctx, ids, now)
	})
	return n, err
}

// OnUserDeleted erases the user's conversations, messages, attachments and
// presence in the consumer's transaction (findme.user.deleted.v1,
// ADR-0023 §16). Object deletions are best effort and idempotent.
func (s *Service) OnUserDeleted(ctx context.Context, tx Tx, user uuid.UUID) error {
	keys, err := tx.DeleteUser(ctx, user)
	if err != nil {
		return err
	}
	if err := s.d.Presence.Delete(ctx, user); err != nil {
		s.d.Logger.WarnContext(ctx, "chat: delete presence", "error", err)
	}
	for _, k := range keys {
		s.dropAttachment(ctx, k)
	}
	return nil
}

// RunUnreadSweep runs SweepUnread every interval until ctx ends.
func RunUnreadSweep(ctx context.Context, s *Service, every time.Duration) error {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if _, err := s.SweepUnread(ctx); err != nil && ctx.Err() == nil {
			s.d.Logger.ErrorContext(ctx, "chat: unread sweep", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
