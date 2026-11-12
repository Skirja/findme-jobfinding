// Package eventstransport holds the NATS consumers of AI (API.md §14):
// account deletions erase the analyses, career paths, recommendations,
// assessments and badges (ADR-0024 §13, ADR-0026 §10).
package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
)

// SubjectUserDeleted is consumed from Auth's stream.
const SubjectUserDeleted = "findme.user.deleted.v1"

// UserDeletedConsumer erases the AI data of deleted accounts.
var UserDeletedConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_AUTH",
	Durable:  "ai-user-deleted",
	Subjects: []string{SubjectUserDeleted},
}

// Eraser deletes a user's AI data inside the consumer's transaction.
type Eraser interface {
	DeleteUserData(ctx context.Context, tx pgx.Tx, user uuid.UUID) error
}

type userDeleted struct {
	UserID uuid.UUID `json:"user_id"`
}

// UserDeletedHandler applies findme.user.deleted.v1.
func UserDeletedHandler(e Eraser) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d userDeleted
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil {
			return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, SubjectUserDeleted)
		}
		return e.DeleteUserData(ctx, tx, d.UserID)
	}
}
