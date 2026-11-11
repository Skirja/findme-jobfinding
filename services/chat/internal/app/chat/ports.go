// Package chat holds the Chat use cases (FR-401–FR-415, ADR-0023): one
// service behind the REST API, the WebSocket gateway, the unread sweep and
// the event consumers, so every path applies the same rules.
package chat

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// Actor is the authenticated caller of a REST request or WebSocket frame.
type Actor struct {
	UserID    uuid.UUID
	Role      string
	SessionID string
}

// Cursor is a keyset position: a time and an id.
type Cursor struct {
	At time.Time
	ID uuid.UUID
}

// ConversationRow is a conversation with the caller's list data.
type ConversationRow struct {
	domain.Conversation
	Last   *domain.LastMessage
	Unread int
}

// UnreadBatch is the newest unread, unnotified message of one conversation
// for one recipient, with every message of the burst (FR-413).
type UnreadBatch struct {
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	SenderID       uuid.UUID
	RecipientID    uuid.UUID
	SentAt         time.Time
	MessageIDs     []uuid.UUID
}

// Tx is the persistence of one transaction (or of the pool, outside one).
type Tx interface {
	// FindConversation returns the conversation of a pair and job context.
	FindConversation(ctx context.Context, seeker, employer uuid.UUID, job *uuid.UUID) (domain.Conversation, error)
	// InsertConversation inserts c unless the pair and job already have one;
	// created is false when it existed (the existing row is returned).
	InsertConversation(ctx context.Context, c domain.Conversation) (out domain.Conversation, created bool, err error)
	GetConversation(ctx context.Context, id uuid.UUID) (domain.Conversation, error)
	// LockConversation reads the conversation FOR UPDATE.
	LockConversation(ctx context.Context, id uuid.UUID) (domain.Conversation, error)
	SetStatus(ctx context.Context, id uuid.UUID, status string, now time.Time) (domain.Conversation, error)
	// InsertMessage stores m, moves last_message_at and reactivates an
	// archived conversation.
	InsertMessage(ctx context.Context, m domain.Message) (domain.Message, error)
	GetMessage(ctx context.Context, conversation, id uuid.UUID) (domain.Message, error)
	ListConversations(ctx context.Context, user uuid.UUID, status string, after *Cursor, limit int) ([]ConversationRow, error)
	GetConversationRow(ctx context.Context, user, id uuid.UUID) (ConversationRow, error)
	ListMessages(ctx context.Context, conversation uuid.UUID, before *Cursor, limit int) ([]domain.Message, error)
	// MarkRead marks the messages of others in conversation sent at or
	// before upTo (all when nil) as read; it returns the count and the newest
	// marked message.
	MarkRead(ctx context.Context, conversation, reader uuid.UUID, upTo *Cursor, now time.Time) (int, *domain.Message, error)
	SharesConversation(ctx context.Context, a, b uuid.UUID) (bool, error)
	PartnerIDs(ctx context.Context, user uuid.UUID) ([]uuid.UUID, error)
	UnreadDue(ctx context.Context, sentBefore, sentAfter time.Time, limit int) ([]UnreadBatch, error)
	MarkNotified(ctx context.Context, ids []uuid.UUID, now time.Time) error
	UpsertPresence(ctx context.Context, p domain.Presence, now time.Time) error
	GetPresence(ctx context.Context, user uuid.UUID) (domain.Presence, error)
	// DeleteUser removes the user's conversations, messages and presence and
	// returns the object keys of the deleted attachments.
	DeleteUser(ctx context.Context, user uuid.UUID) ([]string, error)
	AddEvent(ctx context.Context, e outbox.Event) error
}

// Store runs transactions.
type Store interface {
	Tx
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// UserSummary is the display data and role of a user (User GetUserSummaries).
type UserSummary struct {
	ID        uuid.UUID
	FullName  string
	AvatarKey string
	Role      string
}

// OrganizationSummary is the display data of an organization.
type OrganizationSummary struct {
	ID      uuid.UUID
	Name    string
	LogoKey string
	Type    string
}

// JobSummary is the display data of a job.
type JobSummary struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Title          string
	Slug           string
	Status         string
}

// MemberOrganization is the organization a user belongs to.
type MemberOrganization struct {
	ID   uuid.UUID
	Type string
}

// Directory reads User and Job (gRPC, cached). Unreachable dependencies
// are domain.ErrUnavailable; unknown ids are left out of the maps.
type Directory interface {
	Users(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]UserSummary, error)
	Organizations(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]OrganizationSummary, error)
	Jobs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]JobSummary, error)
	// MemberOrganization is domain.ErrNotFound for a user without one.
	MemberOrganization(ctx context.Context, user uuid.UUID) (MemberOrganization, error)
}

// Presigned is a URL the browser calls directly.
type Presigned struct {
	URL     string
	Method  string
	Headers map[string]string
	Expires time.Time
}

// StoredObject is a confirmed upload.
type StoredObject struct {
	Size        int64
	ContentType string
}

// Objects is the object storage (Garage): attachments live in findme-chat,
// avatars and logos in findme-media.
type Objects interface {
	// PresignAttachmentPut is domain.ErrInvalidFile for a wrong type or size.
	PresignAttachmentPut(ctx context.Context, key, contentType string, length int64) (Presigned, error)
	// ConfirmAttachment is domain.ErrInvalidFile when the object is missing,
	// too large or not an allowed kind.
	ConfirmAttachment(ctx context.Context, key string) (StoredObject, error)
	MoveAttachment(ctx context.Context, src, dst string) error
	DeleteAttachment(ctx context.Context, key string) error
	AttachmentURL(ctx context.Context, key string) (string, error)
	MediaURL(ctx context.Context, key string) (string, error)
}

// UploadTicket records an issued attachment upload (ADR-0011, 10 minutes).
type UploadTicket struct {
	UserID         uuid.UUID `json:"user_id"`
	ObjectKey      string    `json:"object_key"`
	ConversationID uuid.UUID `json:"conversation_id"`
	FileName       string    `json:"file_name"`
	ContentType    string    `json:"content_type"`
}

// TicketOwner implements uploadticket.Keyed.
func (t UploadTicket) TicketOwner() uuid.UUID { return t.UserID }

// TicketKey implements uploadticket.Keyed.
func (t UploadTicket) TicketKey() string { return t.ObjectKey }

// UploadTickets stores upload tickets per user.
type UploadTickets interface {
	Put(ctx context.Context, t UploadTicket, ttl time.Duration) error
	Peek(ctx context.Context, user uuid.UUID, key string) (UploadTicket, error)
	Take(ctx context.Context, user uuid.UUID, key string) (UploadTicket, error)
}

// Session is what a WebSocket ticket is bound to (FR-415).
type Session struct {
	UserID    uuid.UUID `json:"user_id"`
	SessionID string    `json:"sid"`
	Role      string    `json:"role"`
	Origin    string    `json:"origin"`
}

// WSTickets stores one-time WebSocket tickets by hash.
type WSTickets interface {
	// Put stores s under hash unless it exists (SET NX EX).
	Put(ctx context.Context, hash string, s Session, ttl time.Duration) error
	// Take reads and deletes atomically (GETDEL); domain.ErrTicketInvalid
	// when missing or expired.
	Take(ctx context.Context, hash string) (Session, error)
}

// Revocations reports revoked sessions (auth:revoked_sid:<sid>).
type Revocations interface {
	IsRevoked(ctx context.Context, sid string) (bool, error)
}

// LivePresence is the Valkey presence with a TTL (FR-414).
type LivePresence interface {
	Set(ctx context.Context, user uuid.UUID, status string, ttl time.Duration) error
	Get(ctx context.Context, users []uuid.UUID) (map[uuid.UUID]string, error)
	Delete(ctx context.Context, user uuid.UUID) error
}

// Frame is one server-to-client WebSocket frame (contracts/websocket/v1).
type Frame struct {
	Type      string `json:"type"`
	RequestID string `json:"request_id,omitempty"`
	Data      any    `json:"data"`
}

// Bus fans frames out to every socket of a user, on any instance (Valkey
// Pub/Sub on chat:user:<id>, ADR-0023 §12).
type Bus interface {
	Publish(ctx context.Context, user uuid.UUID, f Frame) error
}

// Limiter limits sends per user (ADR-0023 §15).
type Limiter interface {
	// Allow is domain.ErrRateLimited (with the wait) when over the limit.
	Allow(ctx context.Context, name string, user uuid.UUID, limit int, window time.Duration) (time.Duration, error)
}
