package eventstransport

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
)

// SubjectUserDeleted erases the user's notification data (API.md §14,
// ERD §15.4).
const SubjectUserDeleted = "findme.user.deleted.v1"

type userDeleted struct {
	UserID uuid.UUID `json:"user_id"`
}

// UserDeletedHandler applies findme.user.deleted.v1 in the consumer's
// transaction.
func UserDeletedHandler(svc *notify.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d userDeleted
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil {
			return malformed(SubjectUserDeleted)
		}
		return svc.OnUserDeleted(ctx, store.Bind(tx), d.UserID)
	}
}
