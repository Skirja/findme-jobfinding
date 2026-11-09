// Package eventstransport holds the NATS consumers of the User service.
package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// SubjectUserRegistered is consumed to create the empty profile (API.md §14).
const SubjectUserRegistered = "findme.user.registered.v1"

// UserRegisteredConsumer is the consumer configuration: durable
// user-profile-bootstrap on Auth's stream (TDD §4.3).
var UserRegisteredConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_AUTH",
	Durable:  "user-profile-bootstrap",
	Subjects: []string{SubjectUserRegistered},
}

// Binder binds the consumer's transaction to the profile store.
type Binder interface {
	Bind(tx pgx.Tx) profile.Tx
}

type userRegistered struct {
	UserID   uuid.UUID `json:"user_id"`
	FullName string    `json:"full_name"`
	Role     string    `json:"role"`
}

// UserRegisteredHandler creates the profile in the same transaction that
// marks the event processed, so a redelivery is a no-op. Malformed data is
// a permanent failure (DLQ).
func UserRegisteredHandler(svc *profile.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d userRegistered
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil || d.Role == "" {
			return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, SubjectUserRegistered)
		}
		return svc.OnUserRegistered(ctx, store.Bind(tx), profile.Registration{
			UserID: d.UserID, FullName: d.FullName, Role: domain.Role(d.Role),
		})
	}
}
