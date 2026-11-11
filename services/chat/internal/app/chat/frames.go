package chat

import (
	"time"

	"github.com/google/uuid"
)

// Server frame types (contracts/websocket/v1/server-frame.schema.json).
const (
	FrameConnection  = "connection"
	FrameMessage     = "message"
	FrameReadReceipt = "read_receipt"
	FramePresence    = "presence"
	FrameTyping      = "typing"
	FrameError       = "error"
	FramePong        = "pong"
)

// AttachmentData is the attachment of a message frame.
type AttachmentData struct {
	FileName    string  `json:"file_name"`
	FileSize    int64   `json:"file_size"`
	ContentType string  `json:"content_type"`
	URL         *string `json:"url"`
}

// MessageData is the data of a message frame; same shape as the REST
// Message.
type MessageData struct {
	ID             uuid.UUID       `json:"id"`
	ConversationID uuid.UUID       `json:"conversation_id"`
	SenderID       uuid.UUID       `json:"sender_id"`
	Content        string          `json:"content"`
	Type           string          `json:"type"`
	Attachment     *AttachmentData `json:"attachment"`
	ReadAt         *time.Time      `json:"read_at"`
	SentAt         time.Time       `json:"sent_at"`
}

// NewMessageData converts a message view.
func NewMessageData(m MessageView) MessageData {
	d := MessageData{
		ID: m.ID, ConversationID: m.ConversationID, SenderID: m.SenderID, Content: m.Content,
		Type: m.Type, ReadAt: m.ReadAt, SentAt: m.SentAt,
	}
	if m.Attachment != nil {
		d.Attachment = &AttachmentData{
			FileName: m.Attachment.FileName, FileSize: m.Attachment.FileSize,
			ContentType: m.Attachment.ContentType, URL: m.AttachmentURL,
		}
	}
	return d
}

// ReadReceiptData is the data of a read_receipt frame (FR-408).
type ReadReceiptData struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	MessageID      uuid.UUID `json:"message_id"`
	ReadAt         time.Time `json:"read_at"`
	ReadBy         uuid.UUID `json:"read_by"`
}

// PresenceData is the data of a presence frame (FR-409).
type PresenceData struct {
	UserID   uuid.UUID  `json:"user_id"`
	Status   string     `json:"status"`
	LastSeen *time.Time `json:"last_seen"`
}

// TypingData is the data of a typing frame (FR-410).
type TypingData struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	UserID         uuid.UUID `json:"user_id"`
	IsTyping       bool      `json:"is_typing"`
}

// ErrorData is the data of an error frame.
type ErrorData struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ConnectionData is the data of the connection frame.
type ConnectionData struct {
	Status string    `json:"status"`
	UserID uuid.UUID `json:"user_id"`
}

// Empty is the data of pong.
type Empty struct{}
