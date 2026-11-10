// Package eventstransport holds the NATS consumers of the Notification
// service (FR-909). Each consumed event has its own file; producing slices
// add theirs (TODO.md, slice D).
package eventstransport

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
)

// Binder binds a consumer's transaction to the notification store.
type Binder interface {
	Bind(tx pgx.Tx) notify.Tx
}

// ContactsConsumer reads the account lifecycle of Auth's stream with one
// durable, so a deletion is applied after the registration it follows
// (ERD §12.3, TDD §4.3).
var ContactsConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_AUTH",
	Durable:  "notification-contacts",
	Subjects: []string{SubjectUserRegistered, SubjectUserDeleted},
}

// ContactsHandler routes the account events by subject.
func ContactsHandler(svc *notify.Service, store Binder) natsx.Handler {
	registered := UserRegisteredHandler(svc, store)
	deleted := UserDeletedHandler(svc, store)
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		switch ev.Type {
		case SubjectUserRegistered:
			return registered(ctx, tx, ev)
		case SubjectUserDeleted:
			return deleted(ctx, tx, ev)
		}
		return fmt.Errorf("%w: unexpected subject %q", natsx.ErrPermanent, ev.Type)
	}
}

func malformed(subject string) error {
	return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, subject)
}
