// Package eventstransport holds the NATS consumers of Chat (API.md §7,
// §14): session revocations close WebSocket connections, account deletions
// erase chat data.
package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
)

// Subjects consumed from Auth's stream.
const (
	SubjectSessionRevoked = "findme.auth.session_revoked.v1"
	SubjectUserDeleted    = "findme.user.deleted.v1"
)

// SessionRevokedConsumer closes the sockets of revoked sessions (FR-415).
var SessionRevokedConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_AUTH",
	Durable:  "chat-session-revoked",
	Subjects: []string{SubjectSessionRevoked},
}

// UserDeletedConsumer erases the chat data of deleted accounts (ADR-0023 §16).
var UserDeletedConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_AUTH",
	Durable:  "chat-user-deleted",
	Subjects: []string{SubjectUserDeleted},
}

func malformed(subject string) error {
	return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, subject)
}

// SessionCloser broadcasts a session close to every Chat instance.
type SessionCloser interface {
	CloseSession(ctx context.Context, sid string) error
}

type sessionRevoked struct {
	SID string `json:"sid"`
}

// SessionRevokedHandler asks every instance to close the sockets of the
// revoked sid. Frames also check auth:revoked_sid on every message, so a
// lost broadcast cannot keep a revoked session talking.
func SessionRevokedHandler(closer SessionCloser) natsx.Handler {
	return func(ctx context.Context, _ pgx.Tx, ev natsx.Event) error {
		var d sessionRevoked
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.SID == "" {
			return malformed(SubjectSessionRevoked)
		}
		return closer.CloseSession(ctx, d.SID)
	}
}

// Binder runs use cases inside the consumer's transaction.
type Binder interface {
	Bind(tx pgx.Tx) chat.Tx
}

type userDeleted struct {
	UserID uuid.UUID `json:"user_id"`
}

// UserDeletedHandler applies findme.user.deleted.v1 in the consumer's
// transaction.
func UserDeletedHandler(svc *chat.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d userDeleted
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil {
			return malformed(SubjectUserDeleted)
		}
		return svc.OnUserDeleted(ctx, store.Bind(tx), d.UserID)
	}
}
