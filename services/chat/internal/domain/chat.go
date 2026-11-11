// Package domain holds the Chat entities and rules (ERD §7, ADR-0023).
package domain

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Roles that may chat (TDD §5.2).
const (
	RoleSeeker   = "seeker"
	RoleEmployer = "employer"
)

// Conversation statuses (ERD §7.1). archived and blocked are shared by both
// participants; blocked is final (ADR-0023 §7).
const (
	StatusActive   = "active"
	StatusArchived = "archived"
	StatusBlocked  = "blocked"
)

// Message types (ERD §7.2). system is written by the server only.
const (
	TypeText   = "text"
	TypeFile   = "file"
	TypeSystem = "system"
)

// Presence statuses (FR-409).
const (
	PresenceOnline  = "online"
	PresenceAway    = "away"
	PresenceOffline = "offline"
)

// MaxContentRunes bounds a message (ADR-0023 §8).
const MaxContentRunes = 2000

// Errors of the chat use cases; transports map them to API.md §15 codes.
var (
	ErrNotFound             = errors.New("chat: not found")
	ErrRoleNotAllowed       = errors.New("chat: role not allowed")
	ErrOrganizationNotFound = errors.New("chat: organization not found")
	ErrBlocked              = errors.New("chat: conversation blocked")
	ErrUnavailable          = errors.New("chat: dependency unavailable")
	ErrUploadNotFound       = errors.New("chat: upload not found")
	ErrInvalidFile          = errors.New("chat: invalid file")
	ErrForbiddenOrigin      = errors.New("chat: origin not allowed")
	ErrTicketInvalid        = errors.New("chat: ticket invalid")
	ErrRateLimited          = errors.New("chat: rate limited")
)

// FieldError is a semantic validation failure on one field (422).
type FieldError struct {
	Field string
	Code  string
}

func (e *FieldError) Error() string { return "chat: invalid " + e.Field + " (" + e.Code + ")" }

// Invalid builds a FieldError.
func Invalid(field, code string) error { return &FieldError{Field: field, Code: code} }

// Conversation is one chat.conversations row.
type Conversation struct {
	ID             uuid.UUID
	SeekerID       uuid.UUID
	EmployerID     uuid.UUID
	OrganizationID *uuid.UUID
	JobID          *uuid.UUID
	Status         string
	LastMessageAt  *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Has reports whether user is a participant.
func (c Conversation) Has(user uuid.UUID) bool { return user == c.SeekerID || user == c.EmployerID }

// Other returns the other participant of user.
func (c Conversation) Other(user uuid.UUID) uuid.UUID {
	if user == c.SeekerID {
		return c.EmployerID
	}
	return c.SeekerID
}

// Attachment is the metadata of a file message (ERD §7.2 metadata).
type Attachment struct {
	ObjectKey   string `json:"file_url"`
	FileName    string `json:"file_name"`
	FileSize    int64  `json:"file_size"`
	ContentType string `json:"content_type"`
}

// Message is one chat.messages row.
type Message struct {
	ID             uuid.UUID
	ConversationID uuid.UUID
	SenderID       uuid.UUID
	Content        string
	Type           string
	Attachment     *Attachment
	ReadAt         *time.Time
	SentAt         time.Time
}

// LastMessage is the preview of a conversation's newest message.
type LastMessage struct {
	ID       uuid.UUID
	Content  string
	Type     string
	SenderID uuid.UUID
	SentAt   time.Time
}

// Presence is the status of one user.
type Presence struct {
	UserID   uuid.UUID
	Status   string
	LastSeen *time.Time
}

// NormalizeContent trims s and checks it is 1–2000 characters without
// control characters other than line breaks (LF, CR) and tab. empty reports a blank
// (or missing) text.
func NormalizeContent(s string) (out string, code string) {
	out = strings.TrimSpace(s)
	if out == "" {
		return "", "required"
	}
	if !utf8.ValidString(out) {
		return "", "invalid_format"
	}
	if utf8.RuneCountInString(out) > MaxContentRunes {
		return "", "too_long"
	}
	for _, r := range out {
		if unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r' {
			return "", "invalid_format"
		}
	}
	return out, ""
}

// ValidPresence reports whether a client may report status (online or
// away; offline is derived from a closed socket).
func ValidPresence(status string) bool { return status == PresenceOnline || status == PresenceAway }
