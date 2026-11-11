package chat

import (
	"context"
	"errors"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// Attachment key prefixes in findme-chat (ADR-0023 §9): uploads land in
// staging and move to the conversation once a message confirms them.
const (
	stagingPrefix    = "chat/upload/"
	attachmentPrefix = "chat/attachments/"
)

// SendInput is one message (FR-404, FR-405).
type SendInput struct {
	Type          string
	Content       *string
	AttachmentKey *string
	// RequestID is echoed on the sender's message frame (WebSocket).
	RequestID string
}

// SendLimitName is the limiter bucket of sends: the operationId of the
// REST send, so WebSocket frames share the REST limit (ADR-0023 §15).
const SendLimitName = "sendMessage"

// AllowSocketSend applies the per-user send limit to a WebSocket message
// frame; the REST send is limited by the contract's x-rate-limit in the
// same bucket. domain.ErrRateLimited when over the limit.
func (s *Service) AllowSocketSend(ctx context.Context, a Actor) error {
	if s.d.Limiter == nil {
		return nil
	}
	_, err := s.d.Limiter.Allow(ctx, SendLimitName, a.UserID, s.cfg.SendLimit, time.Minute)
	return err
}

// SendMessage stores a text or file message and fans it out to both
// participants (FR-404, FR-405). The REST fallback and the WebSocket frame
// run this same use case.
func (s *Service) SendMessage(ctx context.Context, a Actor, conversationID uuid.UUID, in SendInput) (MessageView, error) {
	if err := allowRole(a); err != nil {
		return MessageView{}, err
	}
	m := domain.Message{ConversationID: conversationID, SenderID: a.UserID, Type: in.Type}
	var caption string
	if in.Content != nil {
		c, code := domain.NormalizeContent(*in.Content)
		if code != "" {
			return MessageView{}, domain.Invalid("content", code)
		}
		caption = c
	}
	switch in.Type {
	case domain.TypeText:
		if in.Content == nil {
			return MessageView{}, domain.Invalid("content", "required")
		}
		if in.AttachmentKey != nil {
			return MessageView{}, domain.Invalid("attachment_key", "not_allowed")
		}
		m.Content = caption
	case domain.TypeFile:
		if in.AttachmentKey == nil || *in.AttachmentKey == "" {
			return MessageView{}, domain.Invalid("attachment_key", "required")
		}
	default:
		return MessageView{}, domain.Invalid("type", "invalid_value")
	}
	// Membership and block are checked before the upload is consumed.
	c, err := s.participant(ctx, s.d.Store, a, conversationID)
	if err != nil {
		return MessageView{}, err
	}
	if c.Status == domain.StatusBlocked {
		return MessageView{}, domain.ErrBlocked
	}
	if in.Type == domain.TypeFile {
		att, err := s.confirmAttachment(ctx, a, conversationID, *in.AttachmentKey)
		if err != nil {
			return MessageView{}, err
		}
		m.Attachment = &att
		m.Content = caption
		if m.Content == "" {
			m.Content = att.FileName
		}
	}
	m.SentAt = s.now()
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		locked, err := tx.LockConversation(ctx, conversationID)
		if err != nil {
			return err
		}
		if locked.Status == domain.StatusBlocked {
			return domain.ErrBlocked
		}
		m, err = tx.InsertMessage(ctx, m)
		return err
	})
	if err != nil {
		if m.Attachment != nil {
			s.dropAttachment(ctx, m.Attachment.ObjectKey)
		}
		return MessageView{}, err
	}
	return s.publishMessage(ctx, c, m, a.UserID, in.RequestID), nil
}

// publishMessage sends the message frame to both participants; only the
// sender's carries the request id.
func (s *Service) publishMessage(ctx context.Context, c domain.Conversation, m domain.Message, sender uuid.UUID, requestID string) MessageView {
	v := s.messageView(ctx, m)
	data := NewMessageData(v)
	s.publish(ctx, Frame{Type: FrameMessage, Data: data}, c.Other(sender))
	s.publish(ctx, Frame{Type: FrameMessage, RequestID: requestID, Data: data}, sender)
	return v
}

// confirmAttachment checks the caller's upload ticket for this
// conversation, verifies the object and moves it out of staging.
func (s *Service) confirmAttachment(ctx context.Context, a Actor, conversationID uuid.UUID, key string) (domain.Attachment, error) {
	t, err := s.d.Uploads.Peek(ctx, a.UserID, key)
	if err != nil || t.ConversationID != conversationID {
		return domain.Attachment{}, domain.ErrUploadNotFound
	}
	obj, err := s.d.Objects.ConfirmAttachment(ctx, key)
	if errors.Is(err, domain.ErrInvalidFile) {
		s.dropAttachment(ctx, key)
		_, _ = s.d.Uploads.Take(ctx, a.UserID, key)
		return domain.Attachment{}, domain.ErrInvalidFile
	}
	if err != nil {
		return domain.Attachment{}, err
	}
	final := attachmentPrefix + conversationID.String() + "/" + path.Base(key)
	if err := s.d.Objects.MoveAttachment(ctx, key, final); err != nil {
		return domain.Attachment{}, err
	}
	if _, err := s.d.Uploads.Take(ctx, a.UserID, key); err != nil {
		s.dropAttachment(ctx, final)
		return domain.Attachment{}, domain.ErrUploadNotFound
	}
	// The sniffed type, not the declared one, describes the stored file.
	return domain.Attachment{ObjectKey: final, FileName: t.FileName, FileSize: obj.Size, ContentType: obj.ContentType}, nil
}

func (s *Service) dropAttachment(ctx context.Context, key string) {
	if err := s.d.Objects.DeleteAttachment(ctx, key); err != nil {
		s.d.Logger.WarnContext(ctx, "chat: delete attachment", "error", err)
	}
}

// UploadInput describes an attachment the browser is about to upload.
type UploadInput struct {
	ContentType string
	Length      int64
	FileName    string
}

// AttachmentUpload is a presigned PUT and its object key.
type AttachmentUpload struct {
	Presigned
	ObjectKey string
}

// CreateAttachmentUpload presigns an attachment upload into staging and
// records a ticket bound to the caller and conversation (ADR-0023 §9).
func (s *Service) CreateAttachmentUpload(ctx context.Context, a Actor, conversationID uuid.UUID, in UploadInput) (AttachmentUpload, error) {
	name := strings.TrimSpace(in.FileName)
	if name == "" || strings.ContainsAny(name, "/\\\x00") {
		return AttachmentUpload{}, domain.Invalid("file_name", "invalid_format")
	}
	c, err := s.participant(ctx, s.d.Store, a, conversationID)
	if err != nil {
		return AttachmentUpload{}, err
	}
	if c.Status == domain.StatusBlocked {
		return AttachmentUpload{}, domain.ErrBlocked
	}
	key := stagingPrefix + a.UserID.String() + "/" + uuid.Must(uuid.NewV7()).String()
	p, err := s.d.Objects.PresignAttachmentPut(ctx, key, in.ContentType, in.Length)
	if err != nil {
		return AttachmentUpload{}, err
	}
	t := UploadTicket{UserID: a.UserID, ObjectKey: key, ConversationID: conversationID, FileName: name, ContentType: in.ContentType}
	if err := s.d.Uploads.Put(ctx, t, s.cfg.UploadTTL); err != nil {
		return AttachmentUpload{}, err
	}
	return AttachmentUpload{Presigned: p, ObjectKey: key}, nil
}

// ListMessages returns the conversation history, newest first (FR-406).
func (s *Service) ListMessages(ctx context.Context, a Actor, conversationID uuid.UUID, cursor string, limit int) (MessagePage, error) {
	if _, err := s.participant(ctx, s.d.Store, a, conversationID); err != nil {
		return MessagePage{}, err
	}
	before, err := decodeCursor(cursor)
	if err != nil {
		return MessagePage{}, err
	}
	limit = clampLimit(limit, 50)
	rows, err := s.d.Store.ListMessages(ctx, conversationID, before, limit+1)
	if err != nil {
		return MessagePage{}, err
	}
	page := MessagePage{Limit: limit}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		next := encodeCursor(Cursor{At: last.SentAt, ID: last.ID})
		page.Next = &next
	}
	page.Items = make([]MessageView, len(rows))
	for i, m := range rows {
		page.Items[i] = s.messageView(ctx, m)
	}
	return page, nil
}

// ReadResult is the outcome of MarkRead.
type ReadResult struct {
	Updated int
	ReadAt  time.Time
}

// MarkRead marks the other participant's messages up to upTo (all when
// nil) as read and sends them a read receipt (FR-407, FR-408).
func (s *Service) MarkRead(ctx context.Context, a Actor, conversationID uuid.UUID, upTo *uuid.UUID) (ReadResult, error) {
	now := s.now()
	var (
		c      domain.Conversation
		n      int
		newest *domain.Message
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		if c, err = s.participant(ctx, tx, a, conversationID); err != nil {
			return err
		}
		var cur *Cursor
		if upTo != nil {
			m, err := tx.GetMessage(ctx, conversationID, *upTo)
			if err != nil {
				return err
			}
			cur = &Cursor{At: m.SentAt, ID: m.ID}
		}
		n, newest, err = tx.MarkRead(ctx, conversationID, a.UserID, cur, now)
		return err
	})
	if err != nil {
		return ReadResult{}, err
	}
	if newest != nil {
		s.publish(ctx, Frame{Type: FrameReadReceipt, Data: ReadReceiptData{
			ConversationID: conversationID, MessageID: newest.ID, ReadAt: now, ReadBy: a.UserID,
		}}, c.Other(a.UserID))
	}
	return ReadResult{Updated: n, ReadAt: now}, nil
}

// Typing relays a typing indicator to the other participant (FR-410).
func (s *Service) Typing(ctx context.Context, a Actor, conversationID uuid.UUID, isTyping bool) error {
	c, err := s.participant(ctx, s.d.Store, a, conversationID)
	if err != nil {
		return err
	}
	if c.Status == domain.StatusBlocked {
		return domain.ErrBlocked
	}
	s.publish(ctx, Frame{Type: FrameTyping, Data: TypingData{ConversationID: conversationID, UserID: a.UserID, IsTyping: isTyping}},
		c.Other(a.UserID))
	return nil
}
